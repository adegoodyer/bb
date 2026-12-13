package logout_test

import (
	"testing"

	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
)

func TestLogout(t *testing.T) {
	e := cmdtest.New(t).TTY()
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth logout"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stderr.String(); got != "✓ Logged out of bitbucket.org account monalisa (mona@example.com)\n" {
		t.Errorf("stderr = %q", got)
	}
	cfg, err := config.Load(e.ConfigDir, e.Keyring)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cfg.Credentials(); err != config.ErrNotLoggedIn {
		t.Errorf("still logged in: %v", err)
	}
	if s, _ := e.Keyring.Get("bb:bitbucket.org", "mona@example.com"); s != "" {
		t.Errorf("token left in keyring")
	}
}

func TestLogoutNotLoggedIn(t *testing.T) {
	e := cmdtest.New(t)

	err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth logout")
	if err == nil || err.Error() != "not logged in to bitbucket.org" {
		t.Errorf("err = %v", err)
	}
}

func TestLogoutActiveAccountSwitchesToAnother(t *testing.T) {
	e := cmdtest.New(t).TTY()
	e.Login(t, "Mona Lisa", "mona@home.example", "ATATT-home")
	e.Login(t, "Mona Lisa", "mona@work.example", "ATATT-work")

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth logout --user mona@work.example"); err != nil {
		t.Fatal(err)
	}
	want := "✓ Logged out of bitbucket.org account Mona Lisa (mona@work.example)\n" +
		"✓ Switched active account for bitbucket.org to Mona Lisa (mona@home.example)\n"
	if got := e.Stderr.String(); got != want {
		t.Errorf("stderr = %q, want %q", got, want)
	}
	if s, _ := e.Keyring.Get("bb:bitbucket.org", "mona@work.example"); s != "" {
		t.Error("token left in keyring")
	}
	cfg, err := config.Load(e.ConfigDir, e.Keyring)
	if err != nil {
		t.Fatal(err)
	}
	if creds, err := cfg.Credentials(); err != nil || creds.Token != "ATATT-home" {
		t.Errorf("creds = %+v, %v; the other account must keep working", creds, err)
	}
}

func TestLogoutPromptsWithSeveralAccounts(t *testing.T) {
	e := cmdtest.New(t).TTY()
	e.Login(t, "Mona Lisa", "mona@home.example", "ATATT-home")
	e.Login(t, "Mona Lisa", "mona@work.example", "ATATT-work")
	e.Prompter.RegisterSelect("What account do you want to log out of?",
		[]string{"Mona Lisa (mona@home.example)", "Mona Lisa (mona@work.example)"},
		func(_, _ string, _ []string) (int, error) { return 0, nil })

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth logout"); err != nil {
		t.Fatal(err)
	}
	if got, want := e.Stderr.String(), "✓ Logged out of bitbucket.org account Mona Lisa (mona@home.example)\n"; got != want {
		t.Errorf("stderr = %q, want %q", got, want)
	}
}

func TestLogoutErrors(t *testing.T) {
	for _, tt := range []struct{ args, want string }{
		{"auth logout", "unable to determine which account to log out of, please specify `--user`"},
		{"auth logout --user nobody", "not logged in to bitbucket.org account nobody"},
	} {
		t.Run(tt.args, func(t *testing.T) {
			e := cmdtest.New(t)
			e.Login(t, "Mona Lisa", "mona@home.example", "ATATT-home")
			e.Login(t, "Mona Lisa", "mona@work.example", "ATATT-work")
			if err := cmdtest.Run(root.NewCmdRoot(e.Factory), tt.args); err == nil || err.Error() != tt.want {
				t.Errorf("err = %v, want %q", err, tt.want)
			}
		})
	}
}
