package view_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

func setup(t *testing.T) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	return e
}

func prJSON(repo string, id int, created time.Time, description string) string {
	pr := map[string]any{
		"id": id, "title": "Fix the thing", "description": description, "state": "OPEN", "draft": false,
		"created_on": created.Format(time.RFC3339Nano), "updated_on": created.Format(time.RFC3339Nano),
		"author":      map[string]any{"nickname": "monalisa", "display_name": "Mona Lisa"},
		"source":      map[string]any{"branch": map[string]any{"name": "fix-thing"}, "commit": map[string]any{"hash": "abc123"}, "repository": map[string]any{"full_name": repo}},
		"destination": map[string]any{"branch": map[string]any{"name": "main"}, "repository": map[string]any{"full_name": repo}},
		"reviewers": []map[string]any{
			{"nickname": "hubot", "display_name": "Hubot"}, {"nickname": "octocat", "display_name": "Octo Cat"}, {"nickname": "lazy", "display_name": "Lazy"},
		},
		"participants": []map[string]any{
			{"user": map[string]any{"nickname": "hubot"}, "role": "REVIEWER", "approved": true, "state": "approved"},
			{"user": map[string]any{"nickname": "octocat"}, "role": "REVIEWER", "approved": false, "state": "changes_requested"},
		},
		"links": map[string]any{"html": map[string]any{"href": "https://bitbucket.org/" + repo + "/pull-requests/12"}},
	}
	b, _ := json.Marshal(pr)
	return string(b)
}

const diffstat = `{"values":[{"lines_added":7,"lines_removed":2,"new":{"path":"a.go"}},{"lines_added":3,"lines_removed":0,"new":{"path":"b.go"}}]}`

var created = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

func stubPR(e *cmdtest.Env, created time.Time) {
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pullrequests/12"),
		httpmock.StringResponse(prJSON("acme/widgets", 12, created, "Fixes **the thing**.")))
}

func run(e *cmdtest.Env, args string) error {
	return cmdtest.Run(root.NewCmdRoot(e.Factory), "pr view "+args)
}

func TestViewPiped(t *testing.T) {
	e := setup(t)
	stubPR(e, created)
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pullrequests/12/diffstat"), httpmock.StringResponse(diffstat))

	if err := run(e, "12 -R acme/widgets"); err != nil {
		t.Fatal(err)
	}
	want := "title:\tFix the thing\n" +
		"state:\tOPEN\n" +
		"author:\tmonalisa\n" +
		"reviewers:\thubot (Approved), octocat (Changes requested), lazy (Requested)\n" +
		"number:\t12\n" +
		"url:\thttps://bitbucket.org/acme/widgets/pull-requests/12\n" +
		"additions:\t10\n" +
		"deletions:\t2\n" +
		"--\n" +
		"Fixes **the thing**.\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%q\nwant:\n%q", got, want)
	}
}

func TestViewTTY(t *testing.T) {
	e := setup(t).TTY()
	stubPR(e, time.Now().Add(-49*time.Hour))
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pullrequests/12/diffstat"), httpmock.StringResponse(diffstat))
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pullrequests/12/statuses"),
		httpmock.StringResponse(`{"values":[{"state":"SUCCESSFUL"},{"state":"FAILED"},{"state":"SUCCESSFUL"}]}`))

	if err := run(e, "12 -R acme/widgets"); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(e.Stdout.String(), "\n"), "\n")
	wantHead := []string{
		"Fix the thing acme/widgets#12",
		"Open • monalisa wants to merge into main from fix-thing • about 2 days ago",
		"+10 -2 • × 1/3 checks failing",
		"Reviewers: hubot (Approved), octocat (Changes requested), lazy (Requested)",
	}
	for i, want := range wantHead {
		if lines[i] != want {
			t.Errorf("line %d = %q, want %q", i, lines[i], want)
		}
	}
	// With no terminal theme glamour uses its plain style: markers kept, margin added.
	if !strings.Contains(e.Stdout.String(), "\n  Fixes **the thing**.") {
		t.Errorf("description not rendered through markdown:\n%s", e.Stdout.String())
	}
	if last := lines[len(lines)-1]; last != "View this pull request on Bitbucket: https://bitbucket.org/acme/widgets/pull-requests/12" {
		t.Errorf("last line = %q", last)
	}
}

func TestViewChecksSummary(t *testing.T) {
	tests := []struct{ statuses, want string }{
		{`[{"state":"SUCCESSFUL"},{"state":"SUCCESSFUL"}]`, "+10 -2 • ✓ Checks passing"},
		{`[{"state":"SUCCESSFUL"},{"state":"INPROGRESS"}]`, "+10 -2 • - Checks pending"},
		{`[]`, "+10 -2"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			e := setup(t).TTY()
			stubPR(e, created)
			e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pullrequests/12/diffstat"), httpmock.StringResponse(diffstat))
			e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pullrequests/12/statuses"), httpmock.StringResponse(`{"values":`+tt.statuses+`}`))
			if err := run(e, "12 -R acme/widgets"); err != nil {
				t.Fatal(err)
			}
			if got := strings.Split(e.Stdout.String(), "\n")[2]; got != tt.want {
				t.Errorf("checks line = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestViewCurrentBranch(t *testing.T) {
	e := setup(t)
	dir := e.GitRepo(t, "origin git@bitbucket.org:acme/widgets.git")
	cmdtest.Git(t, dir, "checkout", "--quiet", "-b", "fix-thing")
	e.HTTP.Register(httpmock.QueryMatcher("GET", "repositories/acme/widgets/pullrequests",
		map[string]string{"q": `source.branch.name = "fix-thing" AND state = "OPEN"`}),
		httpmock.StringResponse(`{"values":[{"id":12}]}`))
	stubPR(e, created)

	if err := run(e, "--json number,reviewRequests"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(e.Stdout.String(), `"number":12`) || !strings.Contains(e.Stdout.String(), `"login":"lazy"`) {
		t.Errorf("stdout = %s", e.Stdout.String())
	}
}

func TestViewBranchWithoutPR(t *testing.T) {
	e := setup(t)
	for _, q := range []string{`source.branch.name = "nope" AND state = "OPEN"`, `source.branch.name = "nope"`} {
		e.HTTP.Register(httpmock.QueryMatcher("GET", "repositories/acme/widgets/pullrequests", map[string]string{"q": q}),
			httpmock.StringResponse(`{"values":[]}`))
	}
	err := run(e, "nope -R acme/widgets")
	if err == nil || err.Error() != `no pull requests found for branch "nope"` {
		t.Errorf("err = %v", err)
	}
}

func TestViewURL(t *testing.T) {
	e := setup(t)
	e.HTTP.Register(httpmock.REST("GET", "repositories/other/gadgets/pullrequests/12"),
		httpmock.StringResponse(prJSON("other/gadgets", 12, created, "")))

	if err := run(e, "https://bitbucket.org/other/gadgets/pull-requests/12/diff --json url"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(e.Stdout.String(), "other/gadgets/pull-requests/12") {
		t.Errorf("stdout = %s", e.Stdout.String())
	}
}

func TestViewComments(t *testing.T) {
	e := setup(t)
	stubPR(e, created)
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pullrequests/12/comments"), httpmock.StringResponse(`{"values":[
		{"id":1,"created_on":"2026-12-02T00:00:00Z","user":{"nickname":"hubot"},"content":{"raw":"Looks good"}},
		{"id":2,"created_on":"2026-12-03T00:00:00Z","user":{"nickname":"octocat"},"content":{"raw":"Typo here"},"inline":{"path":"a.go","to":42}},
		{"id":3,"created_on":"2026-12-04T00:00:00Z","user":{"nickname":"x"},"content":{"raw":"gone"},"deleted":true}
	]}`))

	if err := run(e, "12 -R acme/widgets --comments"); err != nil {
		t.Fatal(err)
	}
	want := "author:\thubot\ncreated:\t2026-12-02T00:00:00Z\n--\nLooks good\n--\n" +
		"author:\toctocat\ncreated:\t2026-12-03T00:00:00Z\npath:\ta.go:42\n--\nTypo here\n--\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%q\nwant:\n%q", got, want)
	}
}

func TestViewWeb(t *testing.T) {
	e := setup(t)
	stubPR(e, created)
	if err := run(e, "12 -R acme/widgets --web"); err != nil {
		t.Fatal(err)
	}
	if want := "https://bitbucket.org/acme/widgets/pull-requests/12"; len(e.Browser.URLs) != 1 || e.Browser.URLs[0] != want {
		t.Errorf("opened %v", e.Browser.URLs)
	}
}

func TestViewJSONWithDiffstat(t *testing.T) {
	e := setup(t)
	stubPR(e, created)
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pullrequests/12/diffstat"), httpmock.StringResponse(diffstat))
	if err := run(e, "12 -R acme/widgets --json additions,deletions,changedFiles,reviewDecision,state"); err != nil {
		t.Fatal(err)
	}
	want := `{"additions":10,"changedFiles":2,"deletions":2,"reviewDecision":"CHANGES_REQUESTED","state":"OPEN"}` + "\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout = %s", got)
	}
}

func TestViewTTYUsesPager(t *testing.T) {
	e := setup(t).TTY()
	t.Setenv("BB_PAGER", "sed s/^/PAGED:/")
	stubPR(e, created)
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pullrequests/12/diffstat"), httpmock.StringResponse(diffstat))
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pullrequests/12/statuses"), httpmock.StringResponse(`{"values":[]}`))

	if err := run(e, "12 -R acme/widgets"); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(e.Stdout.String(), "PAGED:Fix the thing acme/widgets#12\n") {
		t.Errorf("output did not go through the pager:\n%s", e.Stdout.String())
	}
}

func TestViewCommentLocations(t *testing.T) {
	for _, tt := range []struct{ inline, text, json string }{
		{`{"path":"a.go","to":42}`, "a.go:42", `{"diffSide":"RIGHT","line":42,"path":"a.go","startLine":null}`},
		{`{"path":"a.go","start_to":10,"to":12}`, "a.go:10-12", `{"diffSide":"RIGHT","line":12,"path":"a.go","startLine":10}`},
		{`{"path":"a.go","from":5}`, "a.go:5 (removed)", `{"diffSide":"LEFT","line":5,"path":"a.go","startLine":null}`},
		{`{"path":"a.go","start_from":4,"from":6}`, "a.go:4-6 (removed)", `{"diffSide":"LEFT","line":6,"path":"a.go","startLine":4}`},
		{`{"path":"a.go"}`, "a.go", `{"diffSide":"RIGHT","line":null,"path":"a.go","startLine":null}`},
	} {
		t.Run(tt.text, func(t *testing.T) {
			stub := func() *cmdtest.Env {
				e := setup(t)
				stubPR(e, created)
				e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pullrequests/12/comments"), httpmock.StringResponse(
					`{"values":[{"id":1,"created_on":"2026-12-02T00:00:00Z","user":{"nickname":"hubot"},"content":{"raw":"Hm"},"inline":`+tt.inline+`}]}`))
				return e
			}
			e := stub()
			if err := run(e, "12 -R acme/widgets --comments"); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(e.Stdout.String(), "\npath:\t"+tt.text+"\n") {
				t.Errorf("stdout:\n%s", e.Stdout.String())
			}
			e = stub()
			if err := cmdtest.RunArgs(root.NewCmdRoot(e.Factory), "pr", "view", "12", "-R", "acme/widgets", "--json", "comments",
				"--jq", ".comments[0] | {diffSide, line, path, startLine} | tojson"); err != nil {
				t.Fatal(err)
			}
			if got := strings.TrimSpace(e.Stdout.String()); got != tt.json {
				t.Errorf("json = %s, want %s", got, tt.json)
			}
		})
	}
}
