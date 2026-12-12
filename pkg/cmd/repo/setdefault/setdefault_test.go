package setdefault_test

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
)

func setup(t *testing.T) (*cmdtest.Env, string) {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	dir := e.GitRepo(t, "origin https://bitbucket.org/monalisa/widgets.git", "upstream git@bitbucket.org:acme/widgets.git")
	return e, dir
}

func run(e *cmdtest.Env, args string) error {
	return cmdtest.Run(root.NewCmdRoot(e.Factory), "repo set-default "+args)
}

// resolved returns remote.<name>.bb-resolved, or "" when unset.
func resolved(t *testing.T, dir, remote string) string {
	t.Helper()
	cmd := exec.Command("git", "config", "remote."+remote+".bb-resolved")
	cmd.Dir = dir
	out, _ := cmd.Output()
	return strings.TrimSpace(string(out))
}

func TestSetDefaultByName(t *testing.T) {
	for _, arg := range []string{"acme/widgets", "upstream"} {
		t.Run(arg, func(t *testing.T) {
			e, dir := setup(t)
			e.TTY()
			if err := run(e, arg); err != nil {
				t.Fatal(err)
			}
			if got := resolved(t, dir, "upstream"); got != "base" {
				t.Errorf("upstream bb-resolved = %q", got)
			}
			if got := e.Stdout.String(); got != "✓ Set acme/widgets as the default repository for the current directory\n" {
				t.Errorf("stdout = %q", got)
			}
		})
	}
}

func TestSetDefaultMovesMarker(t *testing.T) {
	e, dir := setup(t)
	cmdtest.Git(t, dir, "config", "remote.upstream.bb-resolved", "base")

	if err := run(e, "monalisa/widgets"); err != nil {
		t.Fatal(err)
	}
	if resolved(t, dir, "origin") != "base" || resolved(t, dir, "upstream") != "" {
		t.Errorf("origin=%q upstream=%q", resolved(t, dir, "origin"), resolved(t, dir, "upstream"))
	}
	if got := e.Stdout.String(); got != "" {
		t.Errorf("want no output when piped, got %q", got)
	}
}

func TestSetDefaultInteractive(t *testing.T) {
	e, dir := setup(t)
	e.TTY()
	e.Prompter.RegisterSelect("Which repository should be the default?", []string{"acme/widgets", "monalisa/widgets"},
		func(_, _ string, _ []string) (int, error) { return 1, nil })

	if err := run(e, ""); err != nil {
		t.Fatal(err)
	}
	if got := resolved(t, dir, "origin"); got != "base" {
		t.Errorf("origin bb-resolved = %q", got)
	}
}

func TestSetDefaultView(t *testing.T) {
	e, dir := setup(t)
	cmdtest.Git(t, dir, "config", "remote.upstream.bb-resolved", "base")

	if err := run(e, "--view"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); got != "acme/widgets\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestSetDefaultUnset(t *testing.T) {
	e, dir := setup(t)
	e.TTY()
	cmdtest.Git(t, dir, "config", "remote.upstream.bb-resolved", "base")

	if err := run(e, "--unset"); err != nil {
		t.Fatal(err)
	}
	if got := resolved(t, dir, "upstream"); got != "" {
		t.Errorf("upstream bb-resolved = %q", got)
	}
	if got := e.Stdout.String(); got != "✓ Unset acme/widgets as default repository\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestSetDefaultErrors(t *testing.T) {
	tests := []struct{ args, want string }{
		{"--view", "no default repository has been set; use `bb repo set-default` to select one"},
		{"acme/nope", "acme/nope does not correspond to any git remotes"},
		{"", "repository required when not running interactively"},
		{"--view --unset", "specify only one of `--view` or `--unset`"},
	}
	for _, tt := range tests {
		t.Run(tt.args, func(t *testing.T) {
			e, _ := setup(t)
			err := run(e, tt.args)
			if err == nil || err.Error() != tt.want {
				t.Errorf("err = %v, want %q", err, tt.want)
			}
		})
	}
	t.Run("outside a git repo", func(t *testing.T) {
		e := cmdtest.New(t)
		e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
		t.Chdir(t.TempDir())
		err := run(e, "acme/widgets")
		if err == nil || err.Error() != "must be run from inside a git repository" {
			t.Errorf("err = %v", err)
		}
	})
}
