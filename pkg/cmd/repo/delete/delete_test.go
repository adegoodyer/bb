package delete_test

import (
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

func setup(t *testing.T) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	return e
}

func run(e *cmdtest.Env, args ...string) error {
	return cmdtest.RunArgs(root.NewCmdRoot(e.Factory), append([]string{"repo", "delete"}, args...)...)
}

func stubDelete(e *cmdtest.Env) {
	e.HTTP.Register(httpmock.REST("DELETE", "repositories/acme/widgets"), httpmock.StatusStringResponse(204, ""))
}

func TestDeleteYes(t *testing.T) {
	e := setup(t).TTY()
	stubDelete(e)
	if err := run(e, "acme/widgets", "--yes"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); got != "✓ Deleted repository acme/widgets\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestDeleteConfirmByTyping(t *testing.T) {
	e := setup(t).TTY()
	e.GitRepo(t, "origin git@bitbucket.org:acme/widgets.git")
	e.Prompter.RegisterInput("Type acme/widgets to confirm deletion:", func(_, _ string) (string, error) { return "acme/widgets", nil })
	stubDelete(e)
	if err := run(e); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteConfirmMismatch(t *testing.T) {
	e := setup(t).TTY()
	e.Prompter.RegisterInput("Type acme/widgets to confirm deletion:", func(_, _ string) (string, error) { return "widgets", nil })
	err := run(e, "acme/widgets")
	if want := "confirmation did not match repository name"; err == nil || err.Error() != want {
		t.Errorf("err = %v", err)
	}
}

func TestDeleteNeedsYesWhenPiped(t *testing.T) {
	e := setup(t)
	err := run(e, "acme/widgets")
	if want := "--yes required when not running interactively"; err == nil || err.Error() != want {
		t.Errorf("err = %v", err)
	}
}
