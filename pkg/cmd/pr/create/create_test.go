package create_test

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

type fixture struct {
	e    *cmdtest.Env
	work string
	bare string
}

// setup clones a local bare acme/widgets (reached as https://bitbucket.org/acme/widgets.git)
// and checks out a new branch fix-thing with the given commit messages, unpushed.
func setup(t *testing.T, commits ...string) *fixture {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	remotes := t.TempDir()
	src := t.TempDir()
	cmdtest.Git(t, src, "init", "--quiet")
	cmdtest.Git(t, src, "commit", "--quiet", "--allow-empty", "-m", "initial")
	bare := filepath.Join(remotes, "acme/widgets.git")
	cmdtest.Git(t, src, "clone", "--quiet", "--bare", src, bare)
	cmdtest.Git(t, remotes, "config", "--global", "url.file://"+remotes+"/.insteadOf", "https://bitbucket.org/")

	parent := t.TempDir()
	cmdtest.Git(t, parent, "clone", "--quiet", "https://bitbucket.org/acme/widgets.git", "work")
	work := filepath.Join(parent, "work")
	cmdtest.Git(t, work, "remote", "set-url", "origin", "https://bitbucket.org/acme/widgets.git")
	cmdtest.Git(t, work, "checkout", "--quiet", "-b", "fix-thing")
	for _, msg := range commits {
		cmdtest.Git(t, work, "commit", "--quiet", "--allow-empty", "-m", msg)
	}
	t.Chdir(work)
	return &fixture{e: e, work: work, bare: bare}
}

func (fx *fixture) push(t *testing.T) {
	cmdtest.Git(t, fx.work, "push", "--quiet", "-u", "origin", "fix-thing")
}

func (fx *fixture) stubNoExistingPR() {
	fx.e.HTTP.Register(httpmock.QueryMatcher("GET", "repositories/acme/widgets/pullrequests", map[string]string{
		"q": `source.branch.name = "fix-thing" AND destination.branch.name = "main" AND state = "OPEN"`,
	}), httpmock.StringResponse(`{"values":[]}`))
}

func (fx *fixture) stubReviewers(defaults string) {
	fx.e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StringResponse(`{"uuid":"{me}","nickname":"monalisa"}`))
	fx.e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/effective-default-reviewers"),
		httpmock.StringResponse(`{"values":[`+defaults+`]}`))
}

// stubCreate captures the POST body into *got.
func (fx *fixture) stubCreate(got *map[string]any) {
	fx.e.HTTP.Register(httpmock.REST("POST", "repositories/acme/widgets/pullrequests"), func(req *http.Request) (*http.Response, error) {
		b, _ := io.ReadAll(req.Body)
		_ = json.Unmarshal(b, got)
		return httpmock.StringResponse(`{"id":7,"links":{"html":{"href":"https://bitbucket.org/acme/widgets/pull-requests/7"}}}`)(req)
	})
}

func (fx *fixture) run(t *testing.T, args ...string) error {
	t.Helper()
	return cmdtest.RunArgs(root.NewCmdRoot(fx.e.Factory), append([]string{"pr", "create"}, args...)...)
}

func assertBody(t *testing.T, got map[string]any, want string) {
	t.Helper()
	var w map[string]any
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, w) {
		g, _ := json.MarshalIndent(got, "", "  ")
		t.Errorf("POST body:\n%s\nwant:\n%s", g, want)
	}
}

func TestCreateWithFlagsAndDefaultReviewers(t *testing.T) {
	fx := setup(t, "Fix the thing")
	fx.push(t)
	fx.stubNoExistingPR()
	fx.stubReviewers(`{"user":{"uuid":"{me}"}},{"user":{"uuid":"{lead}"}}`)
	var body map[string]any
	fx.stubCreate(&body)

	if err := fx.run(t, "-B", "main", "-t", "Fix the thing", "-b", "Details here"); err != nil {
		t.Fatalf("%v\n%s", err, fx.e.Stderr.String())
	}
	assertBody(t, body, `{
		"title": "Fix the thing", "description": "Details here",
		"source": {"branch": {"name": "fix-thing"}},
		"destination": {"branch": {"name": "main"}},
		"reviewers": [{"uuid": "{lead}"}],
		"draft": false, "close_source_branch": false
	}`)
	if got := fx.e.Stdout.String(); got != "https://bitbucket.org/acme/widgets/pull-requests/7\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestCreatePushesUnpushedBranch(t *testing.T) {
	fx := setup(t, "Fix the thing")
	fx.stubNoExistingPR()
	fx.stubReviewers("")
	var body map[string]any
	fx.stubCreate(&body)

	if err := fx.run(t, "-B", "main", "-t", "T", "-b", "B"); err != nil {
		t.Fatalf("%v\n%s", err, fx.e.Stderr.String())
	}
	if out := cmdtest.Git(t, fx.work, "ls-remote", "--heads", fx.bare, "fix-thing"); !strings.Contains(out, "refs/heads/fix-thing") {
		t.Errorf("branch not pushed: %q", out)
	}
	if got := cmdtest.Git(t, fx.work, "config", "branch.fix-thing.remote"); got != "origin" {
		t.Errorf("upstream not set: %q", got)
	}
}

func TestCreateUsesRepoMainBranchAsDefaultBase(t *testing.T) {
	fx := setup(t, "Fix the thing")
	fx.push(t)
	fx.e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets"), httpmock.StringResponse(`{"mainbranch":{"name":"main"}}`))
	fx.stubNoExistingPR()
	fx.stubReviewers("")
	var body map[string]any
	fx.stubCreate(&body)

	if err := fx.run(t, "-t", "T", "-b", "B"); err != nil {
		t.Fatalf("%v\n%s", err, fx.e.Stderr.String())
	}
	if body["destination"].(map[string]any)["branch"].(map[string]any)["name"] != "main" {
		t.Errorf("destination = %v", body["destination"])
	}
}

func TestCreateExistingPR(t *testing.T) {
	fx := setup(t, "Fix the thing")
	fx.push(t)
	fx.e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pullrequests"), httpmock.StringResponse(
		`{"values":[{"id":3,"links":{"html":{"href":"https://bitbucket.org/acme/widgets/pull-requests/3"}}}]}`))

	err := fx.run(t, "-B", "main", "-t", "T", "-b", "B")
	want := "a pull request for branch \"fix-thing\" into branch \"main\" already exists:\nhttps://bitbucket.org/acme/widgets/pull-requests/3"
	if err == nil || err.Error() != want {
		t.Errorf("err = %v", err)
	}
}

func TestCreateFill(t *testing.T) {
	tests := []struct {
		name, flag   string
		commits      []string
		title, descr string
	}{
		{"one commit", "--fill", []string{"Fix the thing\n\nIt was broken."}, "Fix the thing", "It was broken."},
		{"several commits", "--fill", []string{"First change", "Second change"}, "Fix thing", "- First change\n- Second change"},
		{"--fill-first", "--fill-first", []string{"First change\n\nWhy first", "Second change"}, "First change", "Why first"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fx := setup(t, tt.commits...)
			fx.push(t)
			fx.stubNoExistingPR()
			fx.stubReviewers("")
			var body map[string]any
			fx.stubCreate(&body)

			if err := fx.run(t, "-B", "main", tt.flag); err != nil {
				t.Fatalf("%v\n%s", err, fx.e.Stderr.String())
			}
			if body["title"] != tt.title || body["description"] != tt.descr {
				t.Errorf("title = %q, description = %q", body["title"], body["description"])
			}
		})
	}
}

func TestCreateReviewerFlag(t *testing.T) {
	fx := setup(t, "Fix the thing")
	fx.push(t)
	fx.stubNoExistingPR()
	fx.e.HTTP.Register(httpmock.REST("GET", "workspaces/acme/members"), httpmock.StringResponse(
		`{"values":[{"user":{"uuid":"{hubot}","nickname":"hubot"}},{"user":{"uuid":"{octo}","nickname":"octocat","display_name":"Octo Cat"}}]}`))
	fx.e.HTTP.Register(httpmock.REST("GET", "workspaces/acme/members"), httpmock.StringResponse(
		`{"values":[{"user":{"uuid":"{hubot}","nickname":"hubot"}},{"user":{"uuid":"{octo}","nickname":"octocat","display_name":"Octo Cat"}}]}`))
	var body map[string]any
	fx.stubCreate(&body)

	if err := fx.run(t, "-B", "main", "-t", "T", "-b", "B", "-r", "hubot", "-r", "Octo Cat", "--no-default-reviewers", "-d", "--close-source-branch"); err != nil {
		t.Fatalf("%v\n%s", err, fx.e.Stderr.String())
	}
	if !reflect.DeepEqual(body["reviewers"], []any{map[string]any{"uuid": "{hubot}"}, map[string]any{"uuid": "{octo}"}}) {
		t.Errorf("reviewers = %v", body["reviewers"])
	}
	if body["draft"] != true || body["close_source_branch"] != true {
		t.Errorf("draft = %v, close_source_branch = %v", body["draft"], body["close_source_branch"])
	}
}

func TestCreateNeedsTitleWhenNotInteractive(t *testing.T) {
	fx := setup(t, "Fix the thing")
	err := fx.run(t, "-B", "main")
	want := "must provide `--title` and `--body` (or `--fill`, `--fill-first` or `--fill-verbose`) when not running interactively"
	if err == nil || err.Error() != want {
		t.Errorf("err = %v", err)
	}
}

func TestCreateDryRun(t *testing.T) {
	fx := setup(t, "Fix the thing")
	fx.push(t)
	fx.stubNoExistingPR()
	fx.stubReviewers(`{"user":{"uuid":"{lead}","nickname":"lead"}}`)

	if err := fx.run(t, "-B", "main", "-t", "Fix it", "-b", "Body text", "--dry-run"); err != nil {
		t.Fatalf("%v\n%s", err, fx.e.Stderr.String())
	}
	want := "title:\tFix it\ndraft:\tfalse\nbase:\tmain\nhead:\tfix-thing\nreviewers:\tlead\nbody:\nBody text\n"
	if got := fx.e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%q\nwant:\n%q", got, want)
	}
}

func TestCreateWeb(t *testing.T) {
	fx := setup(t, "Fix the thing")
	fx.push(t)
	if err := fx.run(t, "-B", "main", "--web"); err != nil {
		t.Fatalf("%v\n%s", err, fx.e.Stderr.String())
	}
	want := "https://bitbucket.org/acme/widgets/pull-requests/new?dest=main&source=fix-thing"
	if len(fx.e.Browser.URLs) != 1 || fx.e.Browser.URLs[0] != want {
		t.Errorf("opened %v, want %s", fx.e.Browser.URLs, want)
	}
}

func TestCreateEditorMode(t *testing.T) {
	fx := setup(t, "Fix the thing")
	fx.push(t)
	fx.stubNoExistingPR()
	fx.stubReviewers("")
	var body map[string]any
	fx.stubCreate(&body)
	script := filepath.Join(t.TempDir(), "editor.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf 'Edited title\\n\\nEdited body\\n' > \"$1\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BB_EDITOR", script)

	if err := fx.run(t, "-B", "main", "-e"); err != nil {
		t.Fatalf("%v\n%s", err, fx.e.Stderr.String())
	}
	if body["title"] != "Edited title" || body["description"] != "Edited body" {
		t.Errorf("title = %q, description = %q", body["title"], body["description"])
	}
}

func TestCreateInteractive(t *testing.T) {
	fx := setup(t, "Fix the thing")
	fx.push(t)
	fx.e.TTY()
	fx.stubNoExistingPR()
	fx.stubReviewers("")
	var body map[string]any
	fx.stubCreate(&body)
	fx.e.Prompter.RegisterInput("Title", func(_, def string) (string, error) {
		if def != "Fix the thing" {
			t.Errorf("title default = %q", def)
		}
		return "Typed title", nil
	})
	fx.e.Prompter.RegisterSelect("Body", []string{"Open an editor", "Skip"}, func(_, _ string, _ []string) (int, error) { return 1, nil })
	fx.e.Prompter.RegisterSelect("What's next?", []string{"Submit", "Submit as draft", "Continue in browser", "Cancel"},
		func(_, _ string, _ []string) (int, error) { return 1, nil })

	if err := fx.run(t, "-B", "main"); err != nil {
		t.Fatalf("%v\n%s", err, fx.e.Stderr.String())
	}
	if body["title"] != "Typed title" || body["draft"] != true {
		t.Errorf("title = %v, draft = %v", body["title"], body["draft"])
	}
	if !strings.Contains(fx.e.Stderr.String(), "\nCreating draft pull request for fix-thing into main in acme/widgets\n\n") {
		t.Errorf("stderr:\n%s", fx.e.Stderr.String())
	}
}
