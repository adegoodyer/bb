package token_test

import (
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
)

func TestToken(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth token"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); got != "ATATT-secret\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestTokenFromEnv(t *testing.T) {
	e := cmdtest.New(t)
	t.Setenv("BB_TOKEN", "ATCTT-env")

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth token"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); got != "ATCTT-env\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestTokenNotLoggedIn(t *testing.T) {
	e := cmdtest.New(t)

	err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth token")
	if err == nil || err.Error() != "no token found for bitbucket.org" {
		t.Errorf("err = %v", err)
	}
}
