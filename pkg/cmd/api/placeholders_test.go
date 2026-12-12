package api_test

import (
	"testing"

	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

func TestPlaceholdersFromGitRepo(t *testing.T) {
	e := loggedIn(t)
	dir := e.GitRepo(t, "origin git@bitbucket.org:acme/widgets.git")
	cmdtest.Git(t, dir, "checkout", "--quiet", "-b", "feature")
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/refs/branches/feature"), httpmock.StringResponse(`{}`))
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets"), httpmock.StringResponse(`{}`))

	if err := run(t, e, "api repositories/{workspace}/{repo}/refs/branches/{branch}"); err != nil {
		t.Fatal(err)
	}
	if err := run(t, e, "api repositories/{owner}/{repo}"); err != nil {
		t.Fatal(err)
	}
}

func TestPlaceholdersFromBBRepo(t *testing.T) {
	e := loggedIn(t)
	t.Chdir(t.TempDir())
	t.Setenv("BB_REPO", "acme/widgets")
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pullrequests"), httpmock.StringResponse(`{}`))

	if err := run(t, e, "api repositories/{workspace}/{repo}/pullrequests"); err != nil {
		t.Fatal(err)
	}
}

func TestPlaceholderErrors(t *testing.T) {
	t.Run("no repository", func(t *testing.T) {
		e := loggedIn(t)
		t.Chdir(t.TempDir())
		err := run(t, e, "api repositories/{workspace}/{repo}")
		want := "not a git repository; run bb inside a clone of a Bitbucket repository, or use -R WORKSPACE/REPO"
		if err == nil || err.Error() != want {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("branch outside a git repo", func(t *testing.T) {
		e := loggedIn(t)
		t.Chdir(t.TempDir())
		t.Setenv("BB_REPO", "acme/widgets")
		err := run(t, e, "api repositories/{workspace}/{repo}/refs/branches/{branch}")
		if err == nil || err.Error() != "unable to determine an appropriate value for the 'branch' placeholder: not a git repository" {
			t.Errorf("err = %v", err)
		}
	})
}
