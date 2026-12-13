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

func TestTokenUser(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "Mona Lisa", "mona@home.example", "ATATT-home")
	e.Login(t, "Mona Lisa", "mona@work.example", "ATATT-work")
	t.Setenv("BB_TOKEN", "ATCTT-env") // --user asks for a stored token

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth token --user mona@home.example"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); got != "ATATT-home\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestTokenUnknownUser(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")

	err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth token --user nobody")
	if err == nil || err.Error() != "no token found for bitbucket.org account nobody" {
		t.Errorf("err = %v", err)
	}
}
