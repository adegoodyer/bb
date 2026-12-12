package list_test

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

func setup(t *testing.T) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	return e
}

func repo(slug, desc string, private, fork bool, updated time.Time) map[string]any {
	r := map[string]any{
		"slug": slug, "full_name": "acme/" + slug, "description": desc, "is_private": private,
		"updated_on": updated.Format(time.RFC3339Nano), "workspace": map[string]any{"slug": "acme"},
	}
	if fork {
		r["parent"] = map[string]any{"full_name": "upstream/" + slug}
	}
	return r
}

func page(size int, next string, repos ...map[string]any) string {
	p := map[string]any{"values": repos, "size": size}
	if next != "" {
		p["next"] = next
	}
	b, _ := json.Marshal(p)
	return string(b)
}

var updated = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

func TestListPiped(t *testing.T) {
	e := setup(t)
	e.HTTP.Register(httpmock.QueryMatcher("GET", "repositories/acme", map[string]string{"pagelen": "30", "sort": "-updated_on", "q": ""}),
		httpmock.StringResponse(page(2, "",
			repo("widgets", "Makes widgets", true, false, updated),
			repo("gadgets", "", false, true, updated))))

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "repo list acme"); err != nil {
		t.Fatal(err)
	}
	want := "acme/widgets\tMakes widgets\tprivate\t2026-12-01T00:00:00Z\n" +
		"acme/gadgets\t\tpublic, fork\t2026-12-01T00:00:00Z\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%q\nwant:\n%q", got, want)
	}
}

func TestListTTY(t *testing.T) {
	e := setup(t).TTY()
	twoDaysAgo := time.Now().Add(-49 * time.Hour)
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme"),
		httpmock.StringResponse(page(5, "https://api.bitbucket.org/2.0/repositories/acme?page=2",
			repo("widgets", "Makes widgets", true, false, twoDaysAgo),
			repo("gadgets", "", false, true, twoDaysAgo))))

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "repo list acme -L 2"); err != nil {
		t.Fatal(err)
	}
	want := "\nShowing 2 of 5 repositories in @acme\n\n" +
		"NAME          DESCRIPTION    INFO          UPDATED\n" +
		"acme/widgets  Makes widgets  private       about 2 days ago\n" +
		"acme/gadgets                 public, fork  about 2 days ago\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
	}
}

func TestListUsesDefaultWorkspace(t *testing.T) {
	e := setup(t)
	cfg, _ := config.Load(e.ConfigDir, e.Keyring)
	_ = cfg.Set("default_workspace", "acme")
	_ = cfg.Write()
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme"), httpmock.StringResponse(page(0, "")))

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "repo list"); err != nil {
		t.Fatal(err)
	}
}

func TestListFiltersBecomeQuery(t *testing.T) {
	e := setup(t)
	e.HTTP.Register(httpmock.QueryMatcher("GET", "repositories/acme", map[string]string{
		"q": `is_private = true AND language = "go" AND project.key = "WID"`,
	}), httpmock.StringResponse(page(0, "")))

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "repo list acme --visibility private --language go --project WID"); err != nil {
		t.Fatal(err)
	}
}

func TestListForkAndSourceFilterAcrossPages(t *testing.T) {
	tests := []struct{ flag, want string }{
		{"--fork", "acme/f1\nacme/f2\n"},
		{"--source", "acme/s1\nacme/s2\n"},
	}
	for _, tt := range tests {
		t.Run(tt.flag, func(t *testing.T) {
			e := setup(t)
			e.HTTP.Register(httpmock.QueryMatcher("GET", "repositories/acme", map[string]string{"page": ""}),
				httpmock.StringResponse(page(6, "https://api.bitbucket.org/2.0/repositories/acme?page=2",
					repo("s1", "", false, false, updated), repo("f1", "", false, true, updated))))
			e.HTTP.Register(httpmock.QueryMatcher("GET", "repositories/acme", map[string]string{"page": "2"}),
				httpmock.StringResponse(page(6, "https://api.bitbucket.org/2.0/repositories/acme?page=3",
					repo("f2", "", false, true, updated), repo("s2", "", false, false, updated), repo("f3", "", false, true, updated))))

			if err := cmdtest.Run(root.NewCmdRoot(e.Factory), fmt.Sprintf("repo list acme -L 2 %s --json nameWithOwner --jq .[].nameWithOwner", tt.flag)); err != nil {
				t.Fatal(err)
			}
			if got := e.Stdout.String(); got != tt.want {
				t.Errorf("stdout = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestListErrors(t *testing.T) {
	tests := []struct{ args, want string }{
		{"repo list", "no workspace given and no default workspace set; pass a workspace or set BB_WORKSPACE"},
		{"repo list acme --visibility internal", "`--visibility internal` is not supported by Bitbucket; use public or private"},
		{"repo list acme --visibility secret", `invalid argument "secret" for "--visibility" flag: valid values are {public|private}`},
		{"repo list acme --fork --source", "specify only one of `--source` or `--fork`"},
		{"repo list acme -L 0", "invalid limit: 0"},
	}
	for _, tt := range tests {
		t.Run(tt.args, func(t *testing.T) {
			e := setup(t)
			err := cmdtest.Run(root.NewCmdRoot(e.Factory), tt.args)
			if err == nil || err.Error() != tt.want {
				t.Errorf("err = %v, want %q", err, tt.want)
			}
		})
	}
}
