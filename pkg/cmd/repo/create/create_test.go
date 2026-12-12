package create_test

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/pkg/cmd/pr/prtest"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

const created = `{"slug":"newrepo","full_name":"acme/newrepo","workspace":{"slug":"acme"},"links":{"html":{"href":"https://bitbucket.org/acme/newrepo"}}}`

func setup(t *testing.T) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	return e
}

func run(e *cmdtest.Env, args ...string) error {
	return cmdtest.RunArgs(root.NewCmdRoot(e.Factory), append([]string{"repo", "create"}, args...)...)
}

func stubCreate(e *cmdtest.Env, got *map[string]any) {
	e.HTTP.Register(httpmock.REST("POST", "repositories/acme/newrepo"), prtest.Capture(got, created))
}

func TestCreateWithFlags(t *testing.T) {
	e := setup(t).TTY()
	var body map[string]any
	stubCreate(e, &body)

	if err := run(e, "acme/newrepo", "--private", "-d", "Makes things", "--project", "WID", "--language", "go", "--fork-policy", "no_forks"); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"scm": "git", "is_private": true, "description": "Makes things", "project": map[string]any{"key": "WID"},
		"language": "go", "fork_policy": "no_forks"}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("POST body = %v", body)
	}
	if got := e.Stdout.String(); got != "✓ Created repository acme/newrepo on Bitbucket\n  https://bitbucket.org/acme/newrepo\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestCreateBareNameUsesDefaultWorkspacePiped(t *testing.T) {
	e := setup(t)
	cfg, _ := config.Load(e.ConfigDir, e.Keyring)
	_ = cfg.Set("default_workspace", "acme")
	_ = cfg.Write()
	var body map[string]any
	stubCreate(e, &body)

	if err := run(e, "newrepo", "--public"); err != nil {
		t.Fatal(err)
	}
	if body["is_private"] != false {
		t.Errorf("body = %v", body)
	}
	if got := e.Stdout.String(); got != "https://bitbucket.org/acme/newrepo\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestCreateFlagErrors(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"acme/newrepo"}, "`--public` or `--private` required when not running interactively"},
		{[]string{"acme/newrepo", "--internal"}, "`--internal` is not supported by Bitbucket; use `--private`"},
		{[]string{"acme/newrepo", "--public", "--private"}, "expected exactly one of `--public` or `--private`"},
		{[]string{"--public"}, "name argument required when not running interactively"},
		{[]string{"acme/newrepo", "--public", "--push"}, "`--push` requires `--source`"},
		{[]string{"acme/newrepo", "--public", "--disable-issues"}, "unknown flag: --disable-issues"},
		{[]string{"acme/newrepo", "--public", "--disable-wiki"}, "unknown flag: --disable-wiki"},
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

func TestCreateFromSourceAndPush(t *testing.T) {
	e := setup(t)
	remotes := t.TempDir()
	cmdtest.Git(t, remotes, "init", "--quiet", "--bare", filepath.Join(remotes, "acme/newrepo.git"))
	cmdtest.Git(t, remotes, "config", "--global", "url.file://"+remotes+"/.insteadOf", "https://bitbucket.org/")
	local := e.GitRepo(t)
	cmdtest.Git(t, local, "commit", "--quiet", "--allow-empty", "-m", "first")
	var body map[string]any
	stubCreate(e, &body)

	if err := run(e, "acme/newrepo", "--private", "--source", ".", "--push"); err != nil {
		t.Fatalf("%v\n%s", err, e.Stderr.String())
	}
	if got := cmdtest.Git(t, local, "config", "remote.origin.url"); got != "https://bitbucket.org/acme/newrepo.git" {
		t.Errorf("origin = %q", got)
	}
	if out := cmdtest.Git(t, local, "ls-remote", "--heads", filepath.Join(remotes, "acme/newrepo.git")); !strings.Contains(out, "refs/heads/main") {
		t.Errorf("not pushed: %q", out)
	}
}

func TestCreateInteractive(t *testing.T) {
	e := setup(t).TTY()
	t.Setenv("BB_WORKSPACE", "acme")
	e.Prompter.RegisterSelect("What would you like to do?", []string{
		"Create a new repository on Bitbucket from scratch", "Push an existing local repository to Bitbucket",
	}, func(_, _ string, _ []string) (int, error) { return 0, nil })
	e.Prompter.RegisterInput("Repository name", func(_, _ string) (string, error) { return "newrepo", nil })
	e.Prompter.RegisterInput("Description", func(_, _ string) (string, error) { return "Shiny", nil })
	e.Prompter.RegisterSelect("Visibility", []string{"Public", "Private"}, func(_, _ string, _ []string) (int, error) { return 1, nil })
	e.HTTP.Register(httpmock.REST("GET", "workspaces/acme/projects"), httpmock.StringResponse(`{"values":[{"key":"WID","name":"Widgets"},{"key":"OPS","name":"Operations"}]}`))
	e.Prompter.RegisterSelect("Project", []string{"WID - Widgets", "OPS - Operations"}, func(_, _ string, _ []string) (int, error) { return 1, nil })
	e.Prompter.RegisterConfirm(`This will create "acme/newrepo" as a private repository on Bitbucket. Continue?`, func(_ string, _ bool) (bool, error) { return true, nil })
	var body map[string]any
	stubCreate(e, &body)

	if err := run(e); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"scm": "git", "is_private": true, "description": "Shiny", "project": map[string]any{"key": "OPS"}}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("POST body = %v", body)
	}
}
