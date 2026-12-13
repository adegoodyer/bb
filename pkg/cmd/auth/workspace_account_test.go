package auth_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

const (
	homeEmail = "mona@home.example"
	workEmail = "mona@work.example"
)

// setup stores two accounts: home is active and belongs to "home" and "shared",
// work belongs to "work" and "shared".
func setup(t *testing.T) *cmdtest.Env {
	t.Helper()
	e := cmdtest.New(t)
	login := func(email, token string, workspaces ...string) {
		e.Login(t, "Mona Lisa", email, token)
		cfg := load(t, e)
		if err := cfg.SaveWorkspaces(email, workspaces); err != nil {
			t.Fatal(err)
		}
	}
	login(workEmail, "ATATT-work", "work", "shared")
	login(homeEmail, "ATATT-home", "home", "shared")
	cfg := load(t, e)
	if err := cfg.Set("default_workspace", "home"); err != nil {
		t.Fatal(err)
	}
	if err := cfg.Write(); err != nil {
		t.Fatal(err)
	}
	return e
}

func load(t *testing.T, e *cmdtest.Env) *config.Config {
	t.Helper()
	cfg, err := config.Load(e.ConfigDir, e.Keyring)
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

// Every request of a command is sent as the account for its workspace,
// including those that don't name one, such as looking up "@me".
func TestAccountFollowsWorkspace(t *testing.T) {
	tests := []struct {
		name, args, remote string
		env                map[string]string
		want               string
	}{
		{name: "-R", args: "pr list -R work/app --author @me", want: workEmail},
		{name: "-R, differing case", args: "pr list -R Work/app", want: workEmail},
		{name: "git remote", args: "pr list --author @me", remote: "origin https://bitbucket.org/work/app.git", want: workEmail},
		{name: "ssh remote", args: "pr status", remote: "origin git@bitbucket.org:work/app.git", want: workEmail},
		{name: "BB_REPO", args: "run list", env: map[string]string{"BB_REPO": "work/app"}, want: workEmail},
		{name: "repository argument", args: "repo view work/app", want: workEmail},
		{name: "workspace argument", args: "repo list work", want: workEmail},
		{name: "--workspace", args: "status --workspace work", want: workEmail},
		{name: "BB_WORKSPACE", args: "repo list", env: map[string]string{"BB_WORKSPACE": "work"}, want: workEmail},
		{name: "pull request by number", args: "pr view 1 -R work/app", want: workEmail},
		{name: "pull request URL outside a clone", args: "pr view https://bitbucket.org/work/app/pull-requests/1", want: workEmail},
		{name: "workspace variables", args: "variable list --workspace work", want: workEmail},
		{name: "snippet", args: "gist view work/abc", want: workEmail},
		{name: "snippets of a workspace", args: "gist list --workspace work", want: workEmail},
		{name: "new repository", args: "repo create work/new --private", want: workEmail},
		{name: "new pull request", args: "pr create -R work/app --head topic --base main --title T --body B", want: workEmail},
		{name: "fork into a workspace", args: "repo fork shared/app --workspace work", want: workEmail},
		{name: "api", args: "api repositories/work/app", want: workEmail},
		{name: "api, full URL", args: "api https://api.bitbucket.org/2.0/workspaces/work/members", want: workEmail},
		{name: "api placeholder", args: "api repositories/{workspace}/{repo}", remote: "origin https://bitbucket.org/work/app.git", want: workEmail},
		{name: "api without a workspace", args: "api user", remote: "origin https://bitbucket.org/work/app.git", want: homeEmail},
		{name: "both belong: the active one", args: "repo view shared/app", want: homeEmail},
		{name: "neither belongs: the active one", args: "repo view elsewhere/app", want: homeEmail},
		{name: "default workspace", args: "repo list", want: homeEmail},
		{name: "account's own keys", args: "ssh-key list", remote: "origin https://bitbucket.org/work/app.git", want: homeEmail},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := setup(t)
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			if tt.remote != "" {
				e.GitRepo(t, tt.remote)
			}
			answer(e)
			_ = cmdtest.Run(root.NewCmdRoot(e.Factory), tt.args) // only who asked matters here
			if len(e.HTTP.Requests) == 0 {
				t.Fatalf("no requests sent; stderr: %s", e.Stderr)
			}
			for _, r := range e.HTTP.Requests {
				if email, _, _ := r.BasicAuth(); email != tt.want {
					t.Errorf("%s %s sent as %q, want %q", r.Method, r.URL.Path, email, tt.want)
				}
			}
		})
	}
}

// answer replies to the user lookup, so commands go on to their next request.
func answer(e *cmdtest.Env) {
	e.HTTP.Optional(httpmock.REST("GET", "user"), httpmock.StringResponse(`{"uuid":"{u-1}","nickname":"Mona Lisa"}`))
}

func TestEnvTokenBeatsWorkspaceAccount(t *testing.T) {
	e := setup(t)
	t.Setenv("BB_TOKEN", "ATCTT-env")
	_ = cmdtest.Run(root.NewCmdRoot(e.Factory), "repo view work/app")
	if got := e.HTTP.Requests[0].Header.Get("Authorization"); got != "Bearer ATCTT-env" {
		t.Errorf("Authorization = %q", got)
	}
}

// A missing token for the chosen account is an error, not a reason to use another.
func TestWorkspaceAccountWithoutToken(t *testing.T) {
	e := setup(t)
	if err := e.Keyring.Delete("bb:bitbucket.org", workEmail); err != nil {
		t.Fatal(err)
	}
	err := cmdtest.Run(root.NewCmdRoot(e.Factory), "repo view work/app")
	want := "no token found for bitbucket.org account Mona Lisa (mona@work.example), which bb uses for the work workspace\nto log in to it again, run: bb auth login"
	if err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
	if len(e.HTTP.Requests) != 0 {
		t.Error("sent a request with another account")
	}
}

func TestGitCredentialFollowsWorkspace(t *testing.T) {
	for _, tt := range []struct{ name, path, want string }{
		{"work", "path=work/app.git\n", "ATATT-work"},
		{"home", "path=home/app.git\n", "ATATT-home"},
		{"both", "path=shared/app.git\n", "ATATT-home"},
		{"no path", "", "ATATT-home"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			e := setup(t)
			e.Stdin.WriteString("protocol=https\nhost=bitbucket.org\n" + tt.path + "\n")
			if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth git-credential get"); err != nil {
				t.Fatal(err)
			}
			if got := e.Stdout.String(); !strings.HasSuffix(got, "password="+tt.want+"\n") {
				t.Errorf("stdout:\n%s\nwant %s", got, tt.want)
			}
		})
	}
}

func workspaces(slugs ...string) httpmock.Responder {
	values := []any{}
	for _, s := range slugs {
		values = append(values, map[string]any{"workspace": map[string]any{"slug": s}})
	}
	return httpmock.JSONResponse(map[string]any{"values": values})
}

func TestLoginRecordsWorkspaces(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "Mona Lisa", homeEmail, "ATATT-home")
	e.Stdin.WriteString("ATATT-work")
	e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StringResponse(`{"uuid":"{u-1}","nickname":"Mona Lisa"}`))
	e.HTTP.Register(httpmock.REST("GET", "user/workspaces"), workspaces("work", "shared"))
	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth login --with-token --email "+workEmail); err != nil {
		t.Fatal(err)
	}
	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth switch"); err != nil {
		t.Fatal(err)
	}
	if creds, err := load(t, e).CredentialsForWorkspace("shared"); err != nil || creds.Email != workEmail {
		t.Errorf("shared uses %+v, %v", creds, err)
	}
}

// Status refreshes the lists: for workspaces joined or left since logging in,
// and for accounts stored by earlier versions, which have none.
func TestStatusRefreshesWorkspaces(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "Mona Lisa", workEmail, "ATATT-work")
	e.Login(t, "Mona Lisa", homeEmail, "ATATT-home")
	for _, slugs := range [][]string{{"home"}, {"work", "new"}} {
		e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StringResponse(`{"uuid":"{u-1}","nickname":"Mona Lisa"}`))
		e.HTTP.Register(httpmock.REST("GET", "user/workspaces"), workspaces(slugs...))
	}
	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth status"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); !strings.Contains(got, "  - Email: mona@work.example\n  - Workspaces: work, new\n") {
		t.Errorf("stdout:\n%s", got)
	}
	if creds, err := load(t, e).CredentialsForWorkspace("new"); err != nil || creds.Email != workEmail {
		t.Errorf("new uses %+v, %v", creds, err)
	}
}

// Status takes a while on the network, so it mustn't undo a switch made in
// another terminal meanwhile.
func TestStatusKeepsConcurrentSwitch(t *testing.T) {
	e := setup(t)
	user := httpmock.StringResponse(`{"uuid":"{u-1}","nickname":"Mona Lisa"}`)
	e.HTTP.Register(httpmock.REST("GET", "user"), user)
	e.HTTP.Register(httpmock.REST("GET", "user/workspaces"), func(r *http.Request) (*http.Response, error) {
		if err := load(t, e).Switch(workEmail); err != nil {
			t.Error(err)
		}
		return workspaces("home", "joined")(r)
	})
	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth status --active"); err != nil {
		t.Fatal(err)
	}
	cfg := load(t, e)
	if creds, _ := cfg.Credentials(); creds.Email != workEmail {
		t.Errorf("active = %s; status undid the switch", creds.Email)
	}
	if creds, _ := cfg.CredentialsForWorkspace("joined"); creds.Email != homeEmail {
		t.Errorf("joined uses %s", creds.Email)
	}
}
