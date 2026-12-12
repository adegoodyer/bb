package rename_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/pr/prtest"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

const warning = "! Other clones, pipelines and links that use the old URL may need updating\n"

func setup(t *testing.T) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	return e
}

func run(e *cmdtest.Env, args ...string) error {
	return cmdtest.RunArgs(root.NewCmdRoot(e.Factory), append([]string{"repo", "rename"}, args...)...)
}

func stubRename(e *cmdtest.Env, body *map[string]any, slug string) {
	e.HTTP.Register(httpmock.REST("PUT", "repositories/acme/widgets"),
		prtest.Capture(body, `{"slug":"`+slug+`","full_name":"acme/`+slug+`","workspace":{"slug":"acme"}}`))
}

func TestRenameUpdatesRemote(t *testing.T) {
	for _, tt := range []struct{ name, remote, want string }{
		{"https", "https://bitbucket.org/acme/widgets.git", "https://bitbucket.org/acme/gadgets.git"},
		{"ssh", "git@bitbucket.org:acme/widgets.git", "git@bitbucket.org:acme/gadgets.git"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			e := setup(t).TTY()
			dir := e.GitRepo(t, "origin "+tt.remote)
			var body map[string]any
			stubRename(e, &body, "gadgets")
			if err := run(e, "gadgets"); err != nil {
				t.Fatal(err)
			}
			if want := map[string]any{"name": "gadgets"}; !reflect.DeepEqual(body, want) {
				t.Errorf("PUT body = %v", body)
			}
			if got := e.Stdout.String(); got != "✓ Renamed repository acme/gadgets\n✓ Updated the \"origin\" remote\n" {
				t.Errorf("stdout = %q", got)
			}
			if got := e.Stderr.String(); got != warning {
				t.Errorf("stderr = %q", got)
			}
			if got := strings.TrimSpace(cmdtest.Git(t, dir, "remote", "get-url", "origin")); got != tt.want {
				t.Errorf("origin = %q, want %q", got, tt.want)
			}
		})
	}
}

// Bitbucket derives the slug from the name; bb reports what it returns.
func TestRenameUsesReturnedSlug(t *testing.T) {
	e := setup(t).TTY()
	dir := e.GitRepo(t, "origin https://bitbucket.org/acme/widgets.git")
	var body map[string]any
	stubRename(e, &body, "gadget-factory")
	if err := run(e, "Gadget Factory"); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(e.Stdout.String(), "✓ Renamed repository acme/gadget-factory\n") {
		t.Errorf("stdout = %q", e.Stdout.String())
	}
	if got := strings.TrimSpace(cmdtest.Git(t, dir, "remote", "get-url", "origin")); got != "https://bitbucket.org/acme/gadget-factory.git" {
		t.Errorf("origin = %q", got)
	}
}

func TestRenamePromptsForName(t *testing.T) {
	e := setup(t).TTY()
	e.GitRepo(t, "origin https://bitbucket.org/acme/widgets.git")
	e.Prompter.RegisterInput("Rename acme/widgets to:", func(_, _ string) (string, error) { return "gadgets", nil })
	var body map[string]any
	stubRename(e, &body, "gadgets")
	if err := run(e); err != nil {
		t.Fatal(err)
	}
	if body["name"] != "gadgets" {
		t.Errorf("PUT body = %v", body)
	}
}

func TestRenameWithRepoFlag(t *testing.T) {
	t.Run("confirms and leaves remotes alone", func(t *testing.T) {
		e := setup(t).TTY()
		dir := e.GitRepo(t, "origin https://bitbucket.org/acme/widgets.git")
		e.Prompter.RegisterConfirm("Rename acme/widgets to gadgets?", func(_ string, _ bool) (bool, error) { return true, nil })
		var body map[string]any
		stubRename(e, &body, "gadgets")
		if err := run(e, "gadgets", "-R", "acme/widgets"); err != nil {
			t.Fatal(err)
		}
		if got := e.Stdout.String(); got != "✓ Renamed repository acme/gadgets\n" {
			t.Errorf("stdout = %q", got)
		}
		if got := strings.TrimSpace(cmdtest.Git(t, dir, "remote", "get-url", "origin")); got != "https://bitbucket.org/acme/widgets.git" {
			t.Errorf("origin changed to %q", got)
		}
	})
	t.Run("declined", func(t *testing.T) {
		e := setup(t).TTY()
		e.Prompter.RegisterConfirm("Rename acme/widgets to gadgets?", func(_ string, _ bool) (bool, error) { return false, nil })
		if err := run(e, "gadgets", "-R", "acme/widgets"); !errors.Is(err, cmdutil.ErrCancel) {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("piped needs --yes", func(t *testing.T) {
		e := setup(t)
		err := run(e, "gadgets", "-R", "acme/widgets")
		if err == nil || err.Error() != "--yes required when passing a single argument" {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("--yes skips the prompt", func(t *testing.T) {
		e := setup(t)
		var body map[string]any
		stubRename(e, &body, "gadgets")
		if err := run(e, "gadgets", "-R", "acme/widgets", "--yes"); err != nil {
			t.Fatal(err)
		}
		if body["name"] != "gadgets" {
			t.Errorf("PUT body = %v", body)
		}
	})
}

func TestRenameNeedsNameWhenPiped(t *testing.T) {
	e := setup(t)
	e.GitRepo(t, "origin https://bitbucket.org/acme/widgets.git")
	err := run(e)
	if err == nil || err.Error() != "new name argument required when not running interactively" {
		t.Errorf("err = %v", err)
	}
}
