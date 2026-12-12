package completion_test

import (
	"strings"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

func TestScripts(t *testing.T) {
	tests := []struct{ args, shellEnv, want string }{
		{"completion -s bash", "", "# bash completion V2 for bb"},
		{"completion -s zsh", "", "#compdef bb"},
		{"completion -s fish", "", "complete -c bb"},
		{"completion -s powershell", "", "Register-ArgumentCompleter"},
		{"completion", "/usr/bin/fish", "complete -c bb"},
	}
	for _, tt := range tests {
		t.Run(tt.args+tt.shellEnv, func(t *testing.T) {
			e := cmdtest.New(t)
			t.Setenv("SHELL", tt.shellEnv)
			if err := cmdtest.Run(root.NewCmdRoot(e.Factory), tt.args); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(e.Stdout.String(), tt.want) {
				t.Errorf("script lacks %q", tt.want)
			}
		})
	}
}

func TestScriptErrors(t *testing.T) {
	tests := []struct{ args, shellEnv, want string }{
		{"completion -s tcsh", "", `unsupported shell type "tcsh"`},
		{"completion", "", "error: the value for `--shell` is required"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			e := cmdtest.New(t)
			t.Setenv("SHELL", tt.shellEnv)
			err := cmdtest.Run(root.NewCmdRoot(e.Factory), tt.args)
			if err == nil || err.Error() != tt.want {
				t.Errorf("err = %v", err)
			}
		})
	}
}

// complete runs cobra's hidden completion request and returns the suggestions.
func complete(t *testing.T, e *cmdtest.Env, args ...string) []string {
	t.Helper()
	if err := cmdtest.RunArgs(root.NewCmdRoot(e.Factory), append([]string{"__complete"}, args...)...); err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, l := range strings.Split(strings.TrimSpace(e.Stdout.String()), "\n") {
		if !strings.HasPrefix(l, ":") {
			out = append(out, l)
		}
	}
	return out
}

func TestCompleteFixedValues(t *testing.T) {
	tests := []struct {
		args []string
		want []string
	}{
		{[]string{"pr", "list", "--state", ""}, []string{"open", "closed", "merged", "all"}},
		{[]string{"pr", "merge", "--strategy", "s"}, []string{"squash", "squash_fast_forward"}},
		{[]string{"repo", "view", "--json", "na"}, []string{"name", "nameWithOwner"}},
		{[]string{"pr", "diff", "--color", ""}, []string{"always", "never", "auto"}},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			e := cmdtest.New(t)
			if got := complete(t, e, tt.args...); strings.Join(got, ",") != strings.Join(tt.want, ",") {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCompleteBranches(t *testing.T) {
	e := cmdtest.New(t)
	dir := e.GitRepo(t, "origin git@bitbucket.org:acme/widgets.git")
	cmdtest.Git(t, dir, "commit", "--quiet", "--allow-empty", "-m", "init")
	cmdtest.Git(t, dir, "branch", "develop")
	cmdtest.Git(t, dir, "branch", "feature/x")
	if got := complete(t, e, "pr", "list", "-B", "de"); strings.Join(got, ",") != "develop" {
		t.Errorf("got %v", got)
	}
}

func TestCompletePullRequests(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pullrequests"), httpmock.StringResponse(
		`{"values":[{"id":12,"title":"Fix the thing"},{"id":9,"title":"Add widgets"}]}`))
	got := complete(t, e, "pr", "view", "-R", "acme/widgets", "")
	if strings.Join(got, ",") != "12\tFix the thing,9\tAdd widgets" {
		t.Errorf("got %q", got)
	}
}

func TestCompleteRepos(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	t.Setenv("BB_WORKSPACE", "acme")
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme"), httpmock.StringResponse(
		`{"values":[{"slug":"widgets","workspace":{"slug":"acme"}},{"slug":"gadgets","workspace":{"slug":"acme"}}]}`))
	got := complete(t, e, "pr", "list", "-R", "")
	if strings.Join(got, ",") != "acme/widgets,acme/gadgets" {
		t.Errorf("got %q", got)
	}
}
