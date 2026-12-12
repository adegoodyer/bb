package view_test

import (
	"testing"

	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

func stubRepoJSON(e *cmdtest.Env, fullName string) {
	e.HTTP.Register(httpmock.REST("GET", "repositories/"+fullName), httpmock.StringResponse(repoJSON))
}

func viewName(t *testing.T, e *cmdtest.Env, args string) error {
	t.Helper()
	return cmdtest.Run(root.NewCmdRoot(e.Factory), "repo view --json name "+args)
}

func TestResolveSingleRemoteURLForms(t *testing.T) {
	for _, u := range []string{
		"https://bitbucket.org/acme/widgets.git",
		"https://monalisa@bitbucket.org/acme/widgets.git",
		"https://bitbucket.org/acme/widgets",
		"git@bitbucket.org:acme/widgets.git",
		"ssh://git@bitbucket.org/acme/widgets.git",
		"ssh://git@altssh.bitbucket.org:443/acme/widgets.git",
	} {
		t.Run(u, func(t *testing.T) {
			e := setup(t)
			e.GitRepo(t, "origin "+u)
			stubRepoJSON(e, "acme/widgets")
			if err := viewName(t, e, ""); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestResolveBBRepoEnvWinsOverRemotes(t *testing.T) {
	e := setup(t)
	e.GitRepo(t, "origin https://bitbucket.org/acme/widgets.git")
	t.Setenv("BB_REPO", "other/gadgets")
	stubRepoJSON(e, "other/gadgets")
	if err := viewName(t, e, ""); err != nil {
		t.Fatal(err)
	}
}

func TestResolveSameRepoOnTwoRemotesIsNotAmbiguous(t *testing.T) {
	e := setup(t)
	e.GitRepo(t, "origin git@bitbucket.org:acme/widgets.git", "mirror https://bitbucket.org/acme/widgets.git")
	stubRepoJSON(e, "acme/widgets")
	if err := viewName(t, e, ""); err != nil {
		t.Fatal(err)
	}
}

func TestResolveMarkedRemoteWins(t *testing.T) {
	e := setup(t)
	dir := e.GitRepo(t, "origin https://bitbucket.org/monalisa/widgets.git", "upstream https://bitbucket.org/acme/widgets.git")
	cmdtest.Git(t, dir, "config", "remote.origin.bb-resolved", "base")
	stubRepoJSON(e, "monalisa/widgets")
	if err := viewName(t, e, ""); err != nil {
		t.Fatal(err)
	}
}

func TestResolveAmbiguousWhenPiped(t *testing.T) {
	e := setup(t)
	e.GitRepo(t, "origin https://bitbucket.org/monalisa/widgets.git", "upstream https://bitbucket.org/acme/widgets.git")

	err := viewName(t, e, "")
	want := "X No default remote repository has been set. To learn more about the default repository, run: bb repo set-default --help"
	if err == nil || err.Error() != want {
		t.Errorf("err = %v", err)
	}
}

func TestResolveAmbiguousPromptsAndRemembers(t *testing.T) {
	e := setup(t).TTY()
	dir := e.GitRepo(t, "origin https://bitbucket.org/monalisa/widgets.git", "upstream https://bitbucket.org/acme/widgets.git")
	e.Prompter.RegisterSelect("Which should be the base repository (used for e.g. querying pull requests) for this directory?",
		[]string{"acme/widgets", "monalisa/widgets"}, func(_, _ string, _ []string) (int, error) { return 0, nil })
	stubRepoJSON(e, "acme/widgets")

	if err := viewName(t, e, ""); err != nil {
		t.Fatal(err)
	}
	if got := cmdtest.Git(t, dir, "config", "remote.upstream.bb-resolved"); got != "base" {
		t.Errorf("remote.upstream.bb-resolved = %q", got)
	}
}

func TestResolveErrors(t *testing.T) {
	t.Run("not a git repo", func(t *testing.T) {
		e := setup(t)
		t.Chdir(t.TempDir())
		err := viewName(t, e, "")
		want := "not a git repository; run bb inside a clone of a Bitbucket repository, or use -R WORKSPACE/REPO"
		if err == nil || err.Error() != want {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("no bitbucket remotes", func(t *testing.T) {
		e := setup(t)
		e.GitRepo(t, "origin https://github.com/acme/widgets.git")
		err := viewName(t, e, "")
		want := "none of the git remotes configured for this repository point to bitbucket.org; use -R WORKSPACE/REPO"
		if err == nil || err.Error() != want {
			t.Errorf("err = %v", err)
		}
	})
}

func TestBareRepoNameUsesDefaultWorkspace(t *testing.T) {
	e := setup(t)
	cfg, err := config.Load(e.ConfigDir, e.Keyring)
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.Set("default_workspace", "acme"); err != nil {
		t.Fatal(err)
	}
	if err := cfg.Write(); err != nil {
		t.Fatal(err)
	}
	stubRepoJSON(e, "acme/widgets")
	if err := viewName(t, e, "widgets"); err != nil {
		t.Fatal(err)
	}
}
