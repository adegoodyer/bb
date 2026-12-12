package search_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

var updated = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

func repoJSON(slug, desc string, private, fork bool) map[string]any {
	r := map[string]any{"slug": slug, "description": desc, "is_private": private, "updated_on": updated.Format(time.RFC3339), "workspace": map[string]any{"slug": "acme"}}
	if fork {
		r["parent"] = map[string]any{"full_name": "other/" + slug}
	}
	return r
}

func js(v any) string { b, _ := json.Marshal(v); return string(b) }

const nameOrDesc = `(name ~ "widget" OR description ~ "widget")`

func TestReposPiped(t *testing.T) {
	e := setup(t)
	e.HTTP.Register(httpmock.QueryMatcher("GET", "repositories/acme", map[string]string{"q": nameOrDesc, "sort": "-updated_on"}),
		httpmock.StringResponse(js(map[string]any{"size": 3, "values": []any{
			repoJSON("widgets", "Makes widgets", true, false), repoJSON("widget-fork", "", false, true), repoJSON("widget-ui", "UI", false, false),
		}})))
	if err := run(e, "repos", "widget"); err != nil {
		t.Fatal(err)
	}
	want := "acme/widgets\tMakes widgets\tprivate\t2026-12-01T10:00:00Z\n" +
		"acme/widget-ui\tUI\tpublic\t2026-12-01T10:00:00Z\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%q\nwant:\n%q", got, want)
	}
}

func TestReposTTYAndFilters(t *testing.T) {
	e := setup(t).TTY()
	e.HTTP.Register(httpmock.QueryMatcher("GET", "repositories/acme", map[string]string{
		"q": nameOrDesc + ` AND language = "go" AND is_private = true`,
	}), httpmock.StringResponse(js(map[string]any{"size": 5, "values": []any{repoJSON("widgets", "Makes widgets", true, false)}})))
	if err := run(e, "repos", "widget", "--language", "go", "--visibility", "private", "-L", "1"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String()[:len("\nShowing 1 of 5 repositories\n\n")]; got != "\nShowing 1 of 5 repositories\n\n" {
		t.Errorf("header = %q", got)
	}
}

func TestReposForksOnly(t *testing.T) {
	e := setup(t)
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme"), httpmock.StringResponse(js(map[string]any{"values": []any{
		repoJSON("widgets", "", false, false), repoJSON("widget-fork", "", false, true),
	}})))
	if err := run(e, "repos", "widget", "--include-forks", "only", "--json", "name", "--jq", ".[].name"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); got != "widget-fork\n" {
		t.Errorf("stdout = %q", got)
	}
}

func prJSON(repo string, id int, title, state string) map[string]any {
	return map[string]any{"id": id, "title": title, "state": state, "updated_on": updated.Format(time.RFC3339),
		"destination": map[string]any{"repository": map[string]any{"full_name": repo}}}
}

const allStates = `(state = "OPEN" OR state = "MERGED" OR state = "DECLINED" OR state = "SUPERSEDED")`
const titleOrDesc = `(title ~ "pager" OR description ~ "pager")`

func TestPRsInRepo(t *testing.T) {
	e := setup(t)
	e.HTTP.Register(httpmock.QueryMatcher("GET", "repositories/acme/widgets/pullrequests", map[string]string{"q": titleOrDesc + " AND " + allStates}),
		httpmock.StringResponse(js(map[string]any{"size": 2, "values": []any{prJSON("acme/widgets", 12, "Fix pager", "OPEN"), prJSON("acme/widgets", 9, "Pager colours", "DECLINED")}})))
	if err := run(e, "prs", "pager", "-R", "acme/widgets"); err != nil {
		t.Fatal(err)
	}
	want := "acme/widgets\t12\topen\tFix pager\t2026-12-01T10:00:00Z\n" +
		"acme/widgets\t9\tclosed\tPager colours\t2026-12-01T10:00:00Z\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%q\nwant:\n%q", got, want)
	}
}

func TestPRsAcrossWorkspaceByAuthor(t *testing.T) {
	e := setup(t).TTY()
	e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StringResponse(`{"uuid":"{me}"}`))
	e.HTTP.Register(httpmock.QueryMatcher("GET", "workspaces/acme/pullrequests/{me}", map[string]string{
		"q":     titleOrDesc + ` AND state = "MERGED" AND draft = true AND destination.branch.name = "main" AND source.branch.name = "feat"`,
		"state": "",
	}), httpmock.StringResponse(js(map[string]any{"size": 1, "values": []any{prJSON("acme/gadgets", 3, "Pager fix", "MERGED")}})))
	if err := run(e, "prs", "pager", "--merged", "--draft", "-B", "main", "-H", "feat"); err != nil {
		t.Fatal(err)
	}
	want := "\nShowing 1 of 1 pull requests\n\n" +
		"REPO          ID  TITLE      UPDATED\n"
	if got := e.Stdout.String(); len(got) < len(want) || got[:len(want)] != want {
		t.Errorf("stdout:\n%q\nwant prefix:\n%q", got, want)
	}
}

func TestPRsStateOpen(t *testing.T) {
	e := setup(t)
	e.HTTP.Register(httpmock.REST("GET", "workspaces/acme/members"), httpmock.StringResponse(`{"values":[{"user":{"uuid":"{hubot}","nickname":"hubot"}}]}`))
	e.HTTP.Register(httpmock.QueryMatcher("GET", "workspaces/acme/pullrequests/{hubot}", map[string]string{"q": titleOrDesc + ` AND state = "OPEN"`}),
		httpmock.StringResponse(js(map[string]any{"values": []any{prJSON("acme/widgets", 12, "Fix pager", "OPEN")}})))
	if err := run(e, "prs", "pager", "--author", "hubot", "--state", "open"); err != nil {
		t.Fatal(err)
	}
}

func TestUnsupportedSearches(t *testing.T) {
	tests := []struct{ sub, want string }{
		{"commits", "Bitbucket's API has no commit search"},
		{"issues", "Bitbucket Cloud removed its issue tracker on 20 August 2026; track issues in Jira instead"},
	}
	for _, tt := range tests {
		t.Run(tt.sub, func(t *testing.T) {
			e := cmdtest.New(t)
			e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
			err := cmdtest.RunArgs(root.NewCmdRoot(e.Factory), "search", tt.sub, "anything", "--author", "x")
			if err == nil || err.Error() != tt.want {
				t.Errorf("err = %v", err)
			}
		})
	}
}
