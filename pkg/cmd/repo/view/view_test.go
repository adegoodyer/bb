package view_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

const repoJSON = `{
	"uuid": "{r-1}", "slug": "widgets", "name": "Widgets", "full_name": "acme/widgets",
	"description": "Makes widgets", "is_private": true, "language": "go",
	"created_on": "2025-01-02T03:04:05.000000+00:00", "updated_on": "2026-12-01T00:00:00.000000+00:00",
	"size": 2048, "website": "", "mainbranch": {"name": "main"},
	"workspace": {"slug": "acme", "uuid": "{w-1}"}, "project": {"key": "WID", "name": "Widgets"},
	"links": {"html": {"href": "https://bitbucket.org/acme/widgets"},
		"clone": [{"name": "https", "href": "https://bitbucket.org/acme/widgets.git"},
		          {"name": "ssh", "href": "git@bitbucket.org:acme/widgets.git"}]}
}`

func setup(t *testing.T) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	return e
}

func stubRepoWithReadme(e *cmdtest.Env, branch string) {
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets"), httpmock.StringResponse(repoJSON))
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/src/"+branch+"/"), httpmock.StringResponse(
		`{"values":[{"type":"commit_directory","path":"docs"},{"type":"commit_file","path":"Readme.md"}]}`))
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/src/"+branch+"/Readme.md"),
		httpmock.StringResponse("# Widgets\n\nHello from the README.\n"))
}

func TestViewPiped(t *testing.T) {
	e := setup(t)
	stubRepoWithReadme(e, "main")

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "repo view acme/widgets"); err != nil {
		t.Fatal(err)
	}
	want := "name:\tacme/widgets\ndescription:\tMakes widgets\n--\n# Widgets\n\nHello from the README.\n\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%q\nwant:\n%q", got, want)
	}
}

func TestViewTTY(t *testing.T) {
	e := setup(t).TTY()
	stubRepoWithReadme(e, "main")

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "repo view acme/widgets"); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(e.Stdout.String(), "\n"), "\n")
	if lines[0] != "acme/widgets" || lines[1] != "Makes widgets" {
		t.Errorf("header lines = %q", lines[:2])
	}
	if !strings.Contains(e.Stdout.String(), "Hello from the README.") {
		t.Errorf("README not rendered:\n%s", e.Stdout.String())
	}
	if last := lines[len(lines)-1]; last != "View this repository on Bitbucket: https://bitbucket.org/acme/widgets" {
		t.Errorf("last line = %q", last)
	}
}

func TestViewTTYNoReadmeNoDescription(t *testing.T) {
	e := setup(t).TTY()
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets"),
		httpmock.StringResponse(strings.Replace(repoJSON, `"Makes widgets"`, `""`, 1)))
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/src/main/"),
		httpmock.StringResponse(`{"values":[{"type":"commit_file","path":"main.go"}]}`))

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "repo view acme/widgets"); err != nil {
		t.Fatal(err)
	}
	want := "acme/widgets\nNo description provided\n\nThis repository does not have a README\n\nView this repository on Bitbucket: https://bitbucket.org/acme/widgets\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%q\nwant:\n%q", got, want)
	}
}

func TestViewWeb(t *testing.T) {
	tests := []struct{ args, wantURL string }{
		{"repo view acme/widgets --web", "https://bitbucket.org/acme/widgets"},
		{"repo view acme/widgets --web --branch feat/x", "https://bitbucket.org/acme/widgets/src/feat/x"},
	}
	for _, tt := range tests {
		t.Run(tt.args, func(t *testing.T) {
			e := setup(t).TTY()
			if err := cmdtest.Run(root.NewCmdRoot(e.Factory), tt.args); err != nil {
				t.Fatal(err)
			}
			if len(e.Browser.URLs) != 1 || e.Browser.URLs[0] != tt.wantURL {
				t.Errorf("opened %v, want %s", e.Browser.URLs, tt.wantURL)
			}
			wantErr := "Opening " + strings.TrimPrefix(tt.wantURL, "https://") + " in your browser.\n"
			if got := e.Stderr.String(); got != wantErr {
				t.Errorf("stderr = %q, want %q", got, wantErr)
			}
		})
	}
}

func TestViewBranch(t *testing.T) {
	e := setup(t)
	stubRepoWithReadme(e, "develop")

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "repo view acme/widgets --branch develop"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(e.Stdout.String(), "Hello from the README.") {
		t.Errorf("stdout:\n%s", e.Stdout.String())
	}
}

func assertJSON(t *testing.T, got, want string) {
	t.Helper()
	var g, w any
	if err := json.Unmarshal([]byte(got), &g); err != nil {
		t.Fatalf("invalid JSON %q: %v", got, err)
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(g, w) {
		t.Errorf("JSON:\n%s\nwant:\n%s", got, want)
	}
}

const allRepoFields = "createdAt,defaultBranchRef,description,diskUsage,homepageUrl,id,isFork,isPrivate,name," +
	"nameWithOwner,owner,parent,primaryLanguage,project,sshUrl,updatedAt,url,visibility"

func TestViewJSON(t *testing.T) {
	e := setup(t)
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets"), httpmock.StringResponse(repoJSON))

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "repo view acme/widgets --json "+allRepoFields); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(e.Stdout.String(), "}\n") {
		t.Errorf("want one JSON object and a newline, got %q", e.Stdout.String())
	}
	assertJSON(t, e.Stdout.String(), `{
		"createdAt": "2025-01-02T03:04:05Z",
		"defaultBranchRef": {"name": "main"},
		"description": "Makes widgets",
		"diskUsage": 2,
		"homepageUrl": "",
		"id": "{r-1}",
		"isFork": false,
		"isPrivate": true,
		"name": "widgets",
		"nameWithOwner": "acme/widgets",
		"owner": {"id": "{w-1}", "login": "acme"},
		"parent": null,
		"primaryLanguage": {"name": "go"},
		"project": {"key": "WID", "name": "Widgets"},
		"sshUrl": "git@bitbucket.org:acme/widgets.git",
		"updatedAt": "2026-12-01T00:00:00Z",
		"url": "https://bitbucket.org/acme/widgets",
		"visibility": "PRIVATE"
	}`)
}

func TestViewJQ(t *testing.T) {
	e := setup(t)
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets"), httpmock.StringResponse(repoJSON))

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "repo view acme/widgets --json name,owner --jq .owner.login"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); got != "acme\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestViewJSONFlagErrors(t *testing.T) {
	fieldList := "  " + strings.ReplaceAll(allRepoFields, ",", "\n  ")
	tests := []struct{ args, want string }{
		{"repo view acme/widgets --json", "Specify one or more comma-separated fields for `--json`:\n" + fieldList},
		{"repo view acme/widgets --json name,nope", "Unknown JSON field: \"nope\"\nAvailable fields:\n" + fieldList},
		{"repo view acme/widgets --jq .name", "cannot use `--jq` without specifying `--json`"},
		{"repo view acme/widgets --template {{.name}}", "cannot use `--template` without specifying `--json`"},
	}
	for _, tt := range tests {
		t.Run(tt.args, func(t *testing.T) {
			e := setup(t)
			err := cmdtest.Run(root.NewCmdRoot(e.Factory), tt.args)
			if err == nil || err.Error() != tt.want {
				t.Errorf("err:\n%v\nwant:\n%s", err, tt.want)
			}
		})
	}
}

func TestViewHelpListsJSONFields(t *testing.T) {
	e := setup(t)
	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "repo view --help"); err != nil {
		t.Fatal(err)
	}
	want := "JSON FIELDS\n" +
		"  createdAt, defaultBranchRef, description, diskUsage, homepageUrl, id, isFork,\n" +
		"  isPrivate, name, nameWithOwner, owner, parent, primaryLanguage, project,\n" +
		"  sshUrl, updatedAt, url, visibility\n"
	if !strings.Contains(e.Stdout.String(), want) {
		t.Errorf("help:\n%s\nwant section:\n%s", e.Stdout.String(), want)
	}
}

func TestViewMissingScopeError(t *testing.T) {
	tests := []struct{ required, want string }{
		{`["read:repository:bitbucket"]`, "your API token is missing the read:repository:bitbucket scope\n" +
			"create a token with it at https://id.atlassian.com/manage-profile/security/api-tokens, then run: bb auth login"},
		{`["read:repository:bitbucket","read:project:bitbucket"]`, "your API token is missing the read:repository:bitbucket and read:project:bitbucket scopes\n" +
			"create a token with them at https://id.atlassian.com/manage-profile/security/api-tokens, then run: bb auth login"},
	}
	for _, tt := range tests {
		t.Run(tt.required, func(t *testing.T) {
			e := setup(t)
			e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets"), httpmock.StatusStringResponse(403,
				`{"type":"error","error":{"message":"Your credentials lack one or more required privilege scopes.",
				  "detail":{"required":`+tt.required+`,"granted":["read:user:bitbucket","read:workspace:bitbucket"]}}}`))
			err := cmdtest.Run(root.NewCmdRoot(e.Factory), "repo view acme/widgets")
			if err == nil || err.Error() != tt.want {
				t.Errorf("err:\n%v\nwant:\n%s", err, tt.want)
			}
		})
	}
}

// Bitbucket's 401 when the email isn't the token owner's gets a clear fix.
func TestViewEmailNotMatchingToken(t *testing.T) {
	e := setup(t)
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets"), httpmock.StatusStringResponse(401,
		`{"type":"error","error":{"message":"API token must be used with an atlassian registered email"}}`))
	err := cmdtest.Run(root.NewCmdRoot(e.Factory), "repo view acme/widgets")
	want := "the email doesn't match the Atlassian account that created the API token\n" +
		"use that account's email: set BB_EMAIL, or run bb auth login"
	if err == nil || err.Error() != want {
		t.Errorf("err:\n%v\nwant:\n%s", err, want)
	}
}

func TestViewBranchWithSlash(t *testing.T) {
	e := setup(t)
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/refs/branches/feat/x"), httpmock.StringResponse(`{"target":{"hash":"abc123"}}`))
	stubRepoWithReadme(e, "abc123")
	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "repo view acme/widgets --branch feat/x"); err != nil {
		t.Fatal(err)
	}
}
