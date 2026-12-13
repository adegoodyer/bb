package login_test

import (
	"strings"
	"testing"

	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

const userJSON = `{"uuid":"{u-1}","account_id":"557058:abc","nickname":"monalisa","display_name":"Mona Lisa"}`

func stubWorkspaces(reg *httpmock.Registry, slugs ...string) {
	values := []map[string]any{}
	for _, s := range slugs {
		values = append(values, map[string]any{"workspace": map[string]any{"slug": s, "name": s}})
	}
	reg.Register(httpmock.REST("GET", "user/workspaces"), httpmock.JSONResponse(map[string]any{"values": values}))
}

func loadConfig(t *testing.T, e *cmdtest.Env) *config.Config {
	t.Helper()
	cfg, err := config.Load(e.ConfigDir, e.Keyring)
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestLoginWithToken(t *testing.T) {
	e := cmdtest.New(t)
	e.Stdin.WriteString("ATATT-secret\n")
	e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StringResponse(userJSON))
	stubWorkspaces(e.HTTP, "acme")

	err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth login --with-token --email mona@example.com")
	if err != nil {
		t.Fatal(err)
	}

	if got := e.Stdout.String() + e.Stderr.String(); got != "" {
		t.Errorf("want no output when not a terminal, got %q", got)
	}
	email, token, ok := e.HTTP.Requests[0].BasicAuth()
	if !ok || email != "mona@example.com" || token != "ATATT-secret" {
		t.Errorf("token not verified with Basic auth: %q %q %v", email, token, ok)
	}
	cfg := loadConfig(t, e)
	creds, err := cfg.Credentials()
	if err != nil {
		t.Fatal(err)
	}
	want := config.Credentials{Email: "mona@example.com", Token: "ATATT-secret", Source: config.SourceKeyring}
	if creds != want {
		t.Errorf("credentials = %+v, want %+v", creds, want)
	}
	if got := cfg.User(); got != "monalisa" {
		t.Errorf("user = %q", got)
	}
	if got := cfg.Get("default_workspace"); got != "acme" {
		t.Errorf("default_workspace = %q, want acme", got)
	}
}

func TestLoginInteractive(t *testing.T) {
	e := cmdtest.New(t).TTY()
	e.Prompter.RegisterSelect("What is your preferred protocol for Git operations on this host?", []string{"HTTPS (default)", "SSH"},
		func(_, _ string, opts []string) (int, error) { return 1, nil })
	e.Prompter.RegisterInput("Atlassian account email:", func(_, _ string) (string, error) { return "mona@example.com", nil })
	e.Prompter.RegisterPassword("Paste your API token:", func(string) (string, error) { return "ATATT-secret", nil })
	e.Prompter.RegisterSelect("Which workspace should be the default?", []string{"acme", "personal"},
		func(_, _ string, opts []string) (int, error) { return 1, nil })
	e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StringResponse(userJSON))
	stubWorkspaces(e.HTTP, "acme", "personal")

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth login"); err != nil {
		t.Fatal(err)
	}

	wantErr := "" +
		"Tip: you can generate an API token here https://id.atlassian.com/manage-profile/security/api-tokens\n" +
		"Use \"Create API token with scopes\" and choose the Bitbucket app.\n" +
		"The minimum required scopes are 'read:user:bitbucket', 'read:workspace:bitbucket'.\n" +
		"- bb config set git_protocol ssh\n" +
		"✓ Configured git protocol\n" +
		"- bb config set default_workspace personal\n" +
		"✓ Configured default workspace\n" +
		"✓ Logged in as monalisa\n"
	if got := e.Stderr.String(); got != wantErr {
		t.Errorf("stderr:\n%s\nwant:\n%s", got, wantErr)
	}
	cfg := loadConfig(t, e)
	if got := cfg.Get("git_protocol"); got != "ssh" {
		t.Errorf("git_protocol = %q", got)
	}
	if got := cfg.Get("default_workspace"); got != "personal" {
		t.Errorf("default_workspace = %q", got)
	}
}

func TestLoginRejectedToken(t *testing.T) {
	e := cmdtest.New(t)
	e.Stdin.WriteString("bad")
	e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StatusStringResponse(401, `{"type":"error","error":{"message":"Unauthorized"}}`))

	err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth login --with-token --email mona@example.com")

	want := "error validating token: Bitbucket rejected the email or API token\n" +
		"- the email must be the one you log in to Atlassian with\n" +
		"- the token must be created with \"Create API token with scopes\", app Bitbucket, including read:user:bitbucket and read:workspace:bitbucket\n" +
		"- see https://github.com/adegoodyer/bb#authenticate"
	if err == nil || err.Error() != want {
		t.Fatalf("err = %v, want %q", err, want)
	}
	if _, err := loadConfig(t, e).Credentials(); err != config.ErrNotLoggedIn {
		t.Errorf("credentials stored after failed login: %v", err)
	}
}

func TestLoginPlainTextStorage(t *testing.T) {
	tests := []struct {
		name        string
		args        string
		keyringDown bool
		wantStderr  string
	}{
		{name: "keyring unavailable", keyringDown: true, wantStderr: "! Authentication credentials saved in plain text\n"},
		{name: "--insecure-storage", args: " --insecure-storage", wantStderr: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := cmdtest.New(t)
			e.Keyring.Fail = tt.keyringDown
			e.Stdin.WriteString("ATATT-secret")
			e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StringResponse(userJSON))
			stubWorkspaces(e.HTTP, "acme")

			if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth login --with-token --email mona@example.com"+tt.args); err != nil {
				t.Fatal(err)
			}
			if got := e.Stderr.String(); got != tt.wantStderr {
				t.Errorf("stderr = %q, want %q", got, tt.wantStderr)
			}
			cfg := loadConfig(t, e)
			creds, err := cfg.Credentials()
			if err != nil {
				t.Fatal(err)
			}
			if creds.Source != cfg.HostsPath() || creds.Token != "ATATT-secret" {
				t.Errorf("creds = %+v, want token from %s", creds, cfg.HostsPath())
			}
		})
	}
}

func TestLoginFlagErrors(t *testing.T) {
	tests := []struct{ args, want string }{
		{"auth login", "--with-token required when not running interactively"},
		{"auth login --with-token", "--email required with --with-token"},
	}
	for _, tt := range tests {
		t.Run(tt.args, func(t *testing.T) {
			e := cmdtest.New(t)
			err := cmdtest.Run(root.NewCmdRoot(e.Factory), tt.args)
			if err == nil || err.Error() != tt.want {
				t.Errorf("err = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestLoginInteractiveDefaultProtocol(t *testing.T) {
	e := cmdtest.New(t).TTY()
	e.Prompter.RegisterSelect("What is your preferred protocol for Git operations on this host?", []string{"HTTPS (default)", "SSH"},
		func(_, def string, opts []string) (int, error) {
			if def != "HTTPS (default)" {
				t.Errorf("default = %q", def)
			}
			return 0, nil
		})
	e.Prompter.RegisterInput("Atlassian account email:", func(_, _ string) (string, error) { return "mona@example.com", nil })
	e.Prompter.RegisterPassword("Paste your API token:", func(string) (string, error) { return "ATATT-secret", nil })
	e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StringResponse(userJSON))
	stubWorkspaces(e.HTTP, "acme")

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth login"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(e.Stderr.String(), "- bb config set git_protocol https\n") {
		t.Errorf("stderr:\n%s", e.Stderr.String())
	}
	if got := loadConfig(t, e).Get("git_protocol"); got != "https" {
		t.Errorf("git_protocol = %q", got)
	}
}

func TestLoginAddsAccount(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@home.example", "ATATT-home")
	e.Stdin.WriteString("ATATT-work")
	e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StringResponse(userJSON))
	stubWorkspaces(e.HTTP, "work")

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth login --with-token --email mona@work.example"); err != nil {
		t.Fatal(err)
	}
	cfg := loadConfig(t, e)
	if creds, _ := cfg.Credentials(); creds.Token != "ATATT-work" {
		t.Errorf("active token = %q, want the new account's", creds.Token)
	}
	if creds, err := cfg.CredentialsFor("mona@home.example"); err != nil || creds.Token != "ATATT-home" {
		t.Errorf("first account = %+v, %v; want it kept", creds, err)
	}
	if got := cfg.Get("default_workspace"); got != "work" {
		t.Errorf("default_workspace = %q", got)
	}
}

// Logging in again, e.g. with a new token, replaces that account's token and
// keeps its default workspace.
func TestLoginAgainReplacesToken(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-old")
	cfg := loadConfig(t, e)
	_ = cfg.Set("default_workspace", "acme")
	if err := cfg.Write(); err != nil {
		t.Fatal(err)
	}
	e.Stdin.WriteString("ATATT-new")
	e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StringResponse(userJSON))
	stubWorkspaces(e.HTTP, "acme", "personal")

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth login --with-token --insecure-storage --email Mona@Example.com"); err != nil {
		t.Fatal(err)
	}
	cfg = loadConfig(t, e)
	if n := len(cfg.Accounts()); n != 1 {
		t.Fatalf("%d accounts, want 1", n)
	}
	if creds, _ := cfg.Credentials(); creds.Token != "ATATT-new" {
		t.Errorf("token = %q", creds.Token)
	}
	if got := cfg.Get("default_workspace"); got != "acme" {
		t.Errorf("default_workspace = %q, want acme", got)
	}
	if s, _ := e.Keyring.Get("bb:bitbucket.org", "mona@example.com"); s != "" {
		t.Error("old token left in keyring")
	}
}
