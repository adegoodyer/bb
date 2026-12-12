package root_test

import (
	"errors"

	"github.com/adegoodyer/bb/pkg/cmdutil"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
)

func TestVersion(t *testing.T) {
	want := "bb version 1.2.3 (2026-12-01)\nhttps://github.com/adegoodyer/bb/releases/tag/v1.2.3\n"
	for _, args := range []string{"--version", "version"} {
		t.Run(args, func(t *testing.T) {
			e := cmdtest.New(t)
			if err := cmdtest.Run(root.NewCmdRoot(e.Factory), args); err != nil {
				t.Fatal(err)
			}
			if got := e.Stdout.String(); got != want {
				t.Errorf("stdout:\n%q\nwant:\n%q", got, want)
			}
		})
	}
}

func TestVersionDevBuild(t *testing.T) {
	e := cmdtest.New(t)
	e.Factory.Version, e.Factory.Date = "dev", ""
	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "version"); err != nil {
		t.Fatal(err)
	}
	want := "bb version dev\nhttps://github.com/adegoodyer/bb/releases/latest\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%q\nwant:\n%q", got, want)
	}
}

func TestAuthRequired(t *testing.T) {
	e := cmdtest.New(t)

	err := cmdtest.Run(root.NewCmdRoot(e.Factory), "api user")

	var authErr *cmdutil.AuthError
	if !errors.As(err, &authErr) {
		t.Fatalf("err = %v, want AuthError", err)
	}
	want := "To get started with bb, please run:  bb auth login\n" +
		"Alternatively, populate the BB_TOKEN environment variable with a Bitbucket API token (and BB_EMAIL with its Atlassian account email)."
	if err.Error() != want {
		t.Errorf("err:\n%s\nwant:\n%s", err, want)
	}
}

func TestAuthNotRequiredForAuthCommands(t *testing.T) {
	e := cmdtest.New(t)

	err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth token")

	var authErr *cmdutil.AuthError
	if errors.As(err, &authErr) {
		t.Fatalf("auth token should report its own error, got AuthError")
	}
}
