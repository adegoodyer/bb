package authswitch_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/cmdutil"
)

func loadConfig(t *testing.T, e *cmdtest.Env) *config.Config {
	t.Helper()
	cfg, err := config.Load(e.ConfigDir, e.Keyring)
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func wantActive(t *testing.T, e *cmdtest.Env, email, token string) {
	t.Helper()
	creds, err := loadConfig(t, e).Credentials()
	if err != nil {
		t.Fatal(err)
	}
	if creds.Email != email || creds.Token != token {
		t.Errorf("active = %s %s, want %s %s", creds.Email, creds.Token, email, token)
	}
}

// Bitbucket nicknames aren't unique, so both accounts can have the same one.
func twoAccounts(t *testing.T, e *cmdtest.Env) {
	e.Login(t, "Mona Lisa", "mona@home.example", "ATATT-home")
	e.Login(t, "Mona Lisa", "mona@work.example", "ATATT-work")
}

func TestSwitchTwoAccountsPicksTheOther(t *testing.T) {
	e := cmdtest.New(t)
	twoAccounts(t, e)
	wantActive(t, e, "mona@work.example", "ATATT-work")

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth switch"); err != nil {
		t.Fatal(err)
	}
	wantActive(t, e, "mona@home.example", "ATATT-home")
	if got, want := e.Stderr.String(), "✓ Switched active account for bitbucket.org to Mona Lisa (mona@home.example)\n"; got != want {
		t.Errorf("stderr = %q, want %q", got, want)
	}
}

func TestSwitchUser(t *testing.T) {
	for _, user := range []string{"octo@example.com", "OCTO@example.com", "octocat"} {
		t.Run(user, func(t *testing.T) {
			e := cmdtest.New(t)
			e.Login(t, "octocat", "octo@example.com", "ATATT-octo")
			twoAccounts(t, e)
			if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth switch --user "+user); err != nil {
				t.Fatal(err)
			}
			wantActive(t, e, "octo@example.com", "ATATT-octo")
		})
	}
}

func TestSwitchPrompts(t *testing.T) {
	e := cmdtest.New(t).TTY()
	e.Login(t, "octocat", "octo@example.com", "ATATT-octo")
	twoAccounts(t, e)
	e.Prompter.RegisterSelect("What account do you want to switch to?",
		[]string{"octocat (octo@example.com)", "Mona Lisa (mona@home.example)", "Mona Lisa (mona@work.example) - active"},
		func(_, _ string, _ []string) (int, error) { return 1, nil })

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth switch"); err != nil {
		t.Fatal(err)
	}
	wantActive(t, e, "mona@home.example", "ATATT-home")
}

func TestSwitchErrors(t *testing.T) {
	tests := []struct {
		name, want string
		args       []string
		setup      func(*testing.T, *cmdtest.Env)
	}{
		{"not logged in", "not logged in to bitbucket.org", nil, func(*testing.T, *cmdtest.Env) {}},
		{"unknown account", "not logged in to bitbucket.org account nobody", []string{"--user", "nobody"}, twoAccounts},
		{"shared nickname", "more than one account is called Mona Lisa; use its email instead: mona@home.example, mona@work.example", []string{"--user", "Mona Lisa"}, twoAccounts},
		{"three accounts, no prompt", "unable to determine which account to switch to, please specify `--user`", nil, func(t *testing.T, e *cmdtest.Env) {
			e.Login(t, "octocat", "octo@example.com", "ATATT-octo")
			twoAccounts(t, e)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := cmdtest.New(t)
			tt.setup(t, e)
			err := cmdtest.RunArgs(root.NewCmdRoot(e.Factory), append([]string{"auth", "switch"}, tt.args...)...)
			if err == nil || err.Error() != tt.want {
				t.Errorf("err = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestSwitchWithEnvToken(t *testing.T) {
	e := cmdtest.New(t)
	twoAccounts(t, e)
	t.Setenv("BB_TOKEN", "ATCTT-env")

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth switch"); err != cmdutil.ErrSilent {
		t.Fatalf("err = %v, want ErrSilent", err)
	}
	want := "The value of the BB_TOKEN environment variable is being used for authentication.\n" +
		"To have bb manage credentials instead, first clear the value from the environment.\n"
	if got := e.Stderr.String(); got != want {
		t.Errorf("stderr = %q, want %q", got, want)
	}
}

// The default workspace belongs to the account, so it changes with it.
func TestSwitchChangesDefaultWorkspace(t *testing.T) {
	e := cmdtest.New(t)
	run := func(args string) {
		t.Helper()
		if err := cmdtest.Run(root.NewCmdRoot(e.Factory), args); err != nil {
			t.Fatal(err)
		}
	}
	workspace := func() string { return loadConfig(t, e).Get("default_workspace") }

	e.Login(t, "Mona Lisa", "mona@home.example", "ATATT-home")
	run("config set default_workspace home")
	e.Login(t, "Mona Lisa", "mona@work.example", "ATATT-work")
	if got := workspace(); got != "" {
		t.Errorf("new account took the other's workspace %q", got)
	}
	run("config set default_workspace work")
	run("auth switch")
	if got := workspace(); got != "home" {
		t.Errorf("default_workspace = %q, want home", got)
	}
	run("auth switch")
	if got := workspace(); got != "work" {
		t.Errorf("default_workspace = %q, want work", got)
	}
	t.Setenv("BB_WORKSPACE", "other")
	if got := workspace(); got != "other" {
		t.Errorf("default_workspace = %q, want BB_WORKSPACE to win", got)
	}
}

// Files written by v0.9.0 and earlier hold one account, with its keyring entry
// under the nickname and its default workspace in config.yml.
func TestUpgradeFromSingleAccount(t *testing.T) {
	for _, plain := range []bool{true, false} {
		name := "keyring"
		if plain {
			name = "plain text"
		}
		t.Run(name, func(t *testing.T) {
			e := cmdtest.New(t)
			hosts := "bitbucket.org:\n    user: Mona Lisa\n    email: mona@home.example\n    git_protocol: https\n"
			if plain {
				hosts += "    token: ATATT-home\n"
			} else if err := e.Keyring.Set("bb:bitbucket.org", "Mona Lisa", "ATATT-home"); err != nil {
				t.Fatal(err)
			}
			for file, body := range map[string]string{"hosts.yml": hosts, "config.yml": "git_protocol: https\ndefault_workspace: home\n"} {
				if err := os.WriteFile(filepath.Join(e.ConfigDir, file), []byte(body), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			wantActive(t, e, "mona@home.example", "ATATT-home")
			if got := loadConfig(t, e).Get("default_workspace"); got != "home" {
				t.Errorf("default_workspace = %q, want home", got)
			}

			e.Login(t, "Mona Lisa", "mona@work.example", "ATATT-work")
			wantActive(t, e, "mona@work.example", "ATATT-work")
			if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth switch"); err != nil {
				t.Fatal(err)
			}
			wantActive(t, e, "mona@home.example", "ATATT-home")
			if got := loadConfig(t, e).Get("default_workspace"); got != "home" {
				t.Errorf("default_workspace after switching back = %q, want home", got)
			}
		})
	}
}

func TestSwitchUserCompletion(t *testing.T) {
	e := cmdtest.New(t)
	twoAccounts(t, e)
	if err := cmdtest.RunArgs(root.NewCmdRoot(e.Factory), "__complete", "auth", "switch", "--user", "mona@h"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); !strings.HasPrefix(got, "mona@home.example\n") || strings.Contains(got, "work") {
		t.Errorf("completion = %q", got)
	}
}
