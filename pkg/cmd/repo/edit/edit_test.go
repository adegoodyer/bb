package edit_test

import (
	"reflect"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/pr/prtest"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

const repoJSON = `{"slug":"widgets","full_name":"acme/widgets","description":"Old","workspace":{"slug":"acme"},"mainbranch":{"name":"main"}}`

func setup(t *testing.T) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	return e
}

func run(e *cmdtest.Env, args ...string) error {
	return cmdtest.RunArgs(root.NewCmdRoot(e.Factory), append([]string{"repo", "edit"}, args...)...)
}

func stubPut(e *cmdtest.Env, got *map[string]any) {
	e.HTTP.Register(httpmock.REST("PUT", "repositories/acme/widgets"), prtest.Capture(got, repoJSON))
}

func TestEditFields(t *testing.T) {
	e := setup(t).TTY()
	var body map[string]any
	stubPut(e, &body)

	err := run(e, "acme/widgets", "-d", "New", "-h", "https://widgets.example", "--default-branch", "develop",
		"--fork-policy", "no_forks", "--language", "go", "--project", "OPS")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"description": "New", "website": "https://widgets.example", "mainbranch": map[string]any{"name": "develop"},
		"fork_policy": "no_forks", "language": "go", "project": map[string]any{"key": "OPS"}}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("PUT body = %v", body)
	}
	if got := e.Stdout.String(); got != "✓ Edited repository acme/widgets\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestEditVisibility(t *testing.T) {
	e := setup(t)
	var body map[string]any
	stubPut(e, &body)
	if err := run(e, "acme/widgets", "--visibility", "private", "--accept-visibility-change-consequences"); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(body, map[string]any{"is_private": true}) {
		t.Errorf("PUT body = %v", body)
	}
}

func TestEditFlagErrors(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"acme/widgets", "--visibility", "public"}, "use of --visibility flag requires --accept-visibility-change-consequences flag"},
		{[]string{"acme/widgets", "--visibility", "internal", "--accept-visibility-change-consequences"}, "invalid --visibility value \"internal\"; Bitbucket supports public or private"},
		{[]string{"acme/widgets"}, "specify properties to edit when not running interactively"},
		{[]string{"acme/widgets", "--enable-issues"}, "unknown flag: --enable-issues"},
		{[]string{"acme/widgets", "--enable-wiki"}, "unknown flag: --enable-wiki"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			e := setup(t)
			err := run(e, tt.args...)
			if err == nil || err.Error() != tt.want {
				t.Errorf("err = %v", err)
			}
		})
	}
}

func TestEditInteractive(t *testing.T) {
	e := setup(t).TTY()
	e.GitRepo(t, "origin git@bitbucket.org:acme/widgets.git")
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets"), httpmock.StringResponse(repoJSON))
	e.Prompter.RegisterMultiSelect("What do you want to edit?", nil,
		[]string{"Description", "Home Page URL", "Default Branch Name", "Visibility", "Fork policy", "Project"},
		func(_ string, _, _ []string) ([]int, error) { return []int{0}, nil })
	e.Prompter.RegisterInput("Description of the repository", func(_, def string) (string, error) {
		if def != "Old" {
			t.Errorf("default = %q", def)
		}
		return "Fresh", nil
	})
	var body map[string]any
	stubPut(e, &body)

	if err := run(e); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(body, map[string]any{"description": "Fresh"}) {
		t.Errorf("PUT body = %v", body)
	}
}

func TestEditInteractiveNothingToChange(t *testing.T) {
	e := setup(t).TTY()
	e.GitRepo(t, "origin git@bitbucket.org:acme/widgets.git")
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets"), httpmock.StringResponse(repoJSON))
	e.Prompter.RegisterMultiSelect("What do you want to edit?", nil,
		[]string{"Description", "Home Page URL", "Default Branch Name", "Visibility", "Fork policy", "Project"},
		func(_ string, _, _ []string) ([]int, error) { return []int{3}, nil })
	e.Prompter.RegisterSelect("Visibility", []string{"public", "private"},
		func(_, _ string, _ []string) (int, error) { return 0, nil })
	e.Prompter.RegisterConfirm("Change acme/widgets's visibility to public?", func(_ string, _ bool) (bool, error) { return false, nil })

	if err := run(e); err != nil { // no PUT is stubbed, so sending one fails
		t.Fatal(err)
	}
	if got := e.Stderr.String(); got != "No changes made.\n" {
		t.Errorf("stderr = %q", got)
	}
	if got := e.Stdout.String(); got != "" {
		t.Errorf("stdout = %q", got)
	}
}
