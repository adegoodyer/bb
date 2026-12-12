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
	if got := e.Stderr.String(); got != "✓ Logged out of bitbucket.org account monalisa\n" {
		t.Errorf("stderr = %q", got)
	}
	cfg, err := config.Load(e.ConfigDir, e.Keyring)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cfg.Credentials(); err != config.ErrNotLoggedIn {
		t.Errorf("still logged in: %v", err)
	}
	if s, _ := e.Keyring.Get("bb:bitbucket.org", "monalisa"); s != "" {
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
