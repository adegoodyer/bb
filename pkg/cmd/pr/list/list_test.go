package list_test

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

func setup(t *testing.T) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	return e
}

func pr(id int, title, branch, state string, created time.Time) map[string]any {
	return map[string]any{
		"id": id, "title": title, "state": state, "draft": false,
		"created_on": created.Format(time.RFC3339Nano), "updated_on": created.Format(time.RFC3339Nano),
		"author":      map[string]any{"nickname": "monalisa", "display_name": "Mona Lisa", "account_id": "557058:m"},
		"source":      map[string]any{"branch": map[string]any{"name": branch}, "repository": map[string]any{"full_name": "acme/widgets"}},
		"destination": map[string]any{"branch": map[string]any{"name": "main"}, "repository": map[string]any{"full_name": "acme/widgets"}},
		"links":       map[string]any{"html": map[string]any{"href": "https://bitbucket.org/acme/widgets/pull-requests/1"}},
	}
}

func page(size int, prs ...map[string]any) string {
	b, _ := json.Marshal(map[string]any{"values": prs, "size": size})
	return string(b)
}

var created = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

func stubList(e *cmdtest.Env, q string, body string) {
	e.HTTP.Register(httpmock.QueryMatcher("GET", "repositories/acme/widgets/pullrequests", map[string]string{"q": q}),
		httpmock.StringResponse(body))
}

func run(e *cmdtest.Env, args string) error {
	return cmdtest.Run(root.NewCmdRoot(e.Factory), "pr list -R acme/widgets "+args)
}

// ignoreNoResults is for tests that only check the query sent.
func ignoreNoResults(err error) error {
	var noResults cmdutil.NoResultsError
	if errors.As(err, &noResults) {
		return nil
	}
	return err
}

func TestListPiped(t *testing.T) {
	e := setup(t)
	e.HTTP.Register(httpmock.QueryMatcher("GET", "repositories/acme/widgets/pullrequests",
		map[string]string{"q": `state = "OPEN"`, "pagelen": "30", "sort": "-created_on"}),
		httpmock.StringResponse(page(2, pr(12, "Fix the thing", "fix-thing", "OPEN", created), pr(9, "Old idea", "old", "DECLINED", created))))

	if err := run(e, ""); err != nil {
		t.Fatal(err)
	}
	want := "12\tFix the thing\tfix-thing\tOPEN\t2026-12-01T00:00:00Z\n" +
		"9\tOld idea\told\tCLOSED\t2026-12-01T00:00:00Z\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%q\nwant:\n%q", got, want)
	}
}

func TestListTTY(t *testing.T) {
	e := setup(t).TTY()
	ago := time.Now().Add(-49 * time.Hour)
	stubList(e, `state = "OPEN"`, page(5, pr(12, "Fix the thing", "fix-thing", "OPEN", ago), pr(11, "Add widgets", "widgets", "OPEN", ago)))

	if err := run(e, "-L 2"); err != nil {
		t.Fatal(err)
	}
	want := "\nShowing 2 of 5 open pull requests in acme/widgets\n\n" +
		"ID   TITLE          BRANCH     CREATED AT\n" +
		"#12  Fix the thing  fix-thing  about 2 days ago\n" +
		"#11  Add widgets    widgets    about 2 days ago\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
	}
}

func TestListStateQueries(t *testing.T) {
	tests := []struct{ state, q string }{
		{"open", `state = "OPEN"`},
		{"merged", `state = "MERGED"`},
		{"closed", `(state = "DECLINED" OR state = "SUPERSEDED" OR state = "MERGED")`},
		{"all", `(state = "OPEN" OR state = "MERGED" OR state = "DECLINED" OR state = "SUPERSEDED")`},
	}
	for _, tt := range tests {
		t.Run(tt.state, func(t *testing.T) {
			e := setup(t)
			stubList(e, tt.q, page(0))
			if err := ignoreNoResults(run(e, "--state "+tt.state)); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestListFilters(t *testing.T) {
	t.Run("author @me, base, head, draft, search", func(t *testing.T) {
		e := setup(t)
		e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StringResponse(`{"uuid":"{u-1}","nickname":"monalisa"}`))
		stubList(e, `state = "OPEN" AND author.uuid = "{u-1}" AND destination.branch.name = "main" AND `+
			`source.branch.name = "feat" AND draft = true AND (title ~ "widget" OR description ~ "widget")`, page(0))
		if err := ignoreNoResults(run(e, "-A @me -B main -H feat -d -S widget")); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("author by display name", func(t *testing.T) {
		e := setup(t)
		e.HTTP.Register(httpmock.REST("GET", "workspaces/acme/members"), httpmock.StringResponse(
			`{"values":[{"user":{"uuid":"{u-2}","nickname":"hubot","display_name":"Hubot Robot"}}]}`))
		stubList(e, `state = "OPEN" AND author.uuid = "{u-2}"`, page(0))
		if err := ignoreNoResults(cmdtest.RunArgs(root.NewCmdRoot(e.Factory), "pr", "list", "-R", "acme/widgets", "-A", "hubot robot")); err != nil {
			t.Fatal(err)
		}
	})
}

func TestListJSON(t *testing.T) {
	e := setup(t)
	stubList(e, `state = "OPEN"`, page(1, pr(12, "Fix the thing", "fix-thing", "OPEN", created)))

	if err := run(e, "--json number,title,state,headRefName,author"); err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	if err := json.Unmarshal(e.Stdout.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0]["number"] != float64(12) || got[0]["headRefName"] != "fix-thing" ||
		got[0]["author"].(map[string]any)["login"] != "monalisa" {
		t.Errorf("got %v", got)
	}
}

func TestListWeb(t *testing.T) {
	e := setup(t)
	if err := run(e, "--web --state merged"); err != nil {
		t.Fatal(err)
	}
	if want := "https://bitbucket.org/acme/widgets/pull-requests/?state=MERGED"; len(e.Browser.URLs) != 1 || e.Browser.URLs[0] != want {
		t.Errorf("opened %v, want %s", e.Browser.URLs, want)
	}
}

func TestListNoResults(t *testing.T) {
	tests := []struct{ args, q, want string }{
		{"", `state = "OPEN"`, "no open pull requests in acme/widgets"},
		{"-H nope", `state = "OPEN" AND source.branch.name = "nope"`, "no pull requests match your search in acme/widgets"},
		{"--state all", `(state = "OPEN" OR state = "MERGED" OR state = "DECLINED" OR state = "SUPERSEDED")`, "no pull requests in acme/widgets"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			e := setup(t).TTY()
			stubList(e, tt.q, page(0))
			err := run(e, tt.args)
			var noResults cmdutil.NoResultsError
			if !errors.As(err, &noResults) || err.Error() != tt.want {
				t.Errorf("err = %v, want NoResultsError %q", err, tt.want)
			}
		})
	}
}

func TestListResolvesRepoFromGit(t *testing.T) {
	e := setup(t)
	e.GitRepo(t, "origin git@bitbucket.org:acme/widgets.git")
	stubList(e, `state = "OPEN"`, page(0))
	err := cmdtest.Run(root.NewCmdRoot(e.Factory), "pr list")
	var noResults cmdutil.NoResultsError
	if !errors.As(err, &noResults) {
		t.Fatalf("err = %v", err)
	}
}

func TestListFlagErrors(t *testing.T) {
	tests := []struct{ args, want string }{
		{"--state bogus", `invalid argument "bogus" for "-s, --state" flag: valid values are {open|closed|merged|all}`},
		{"-L 0", "invalid limit: 0"},
	}
	for _, tt := range tests {
		t.Run(tt.args, func(t *testing.T) {
			e := setup(t)
			err := run(e, tt.args)
			if err == nil || err.Error() != tt.want {
				t.Errorf("err = %v, want %q", err, tt.want)
			}
		})
	}
}
