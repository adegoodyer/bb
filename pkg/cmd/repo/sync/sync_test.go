package sync_test

import (
	"path/filepath"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

type fixture struct {
	e      *cmdtest.Env
	local  string
	newest string // commit on the remote's main that local lacks
}

// setup makes a bare acme/widgets whose main is one commit ahead of a local clone.
func setup(t *testing.T) *fixture {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	remotes := t.TempDir()
	bare := filepath.Join(remotes, "acme/widgets.git")
	src := t.TempDir()
	cmdtest.Git(t, src, "init", "--quiet")
	cmdtest.Git(t, src, "commit", "--quiet", "--allow-empty", "-m", "A")
	cmdtest.Git(t, src, "branch", "develop")
	cmdtest.Git(t, src, "clone", "--quiet", "--bare", src, bare)
	cmdtest.Git(t, remotes, "config", "--global", "url.file://"+remotes+"/.insteadOf", "https://bitbucket.org/")

	parent := t.TempDir()
	cmdtest.Git(t, parent, "clone", "--quiet", "https://bitbucket.org/acme/widgets.git", "local")
	local := filepath.Join(parent, "local")
	cmdtest.Git(t, local, "remote", "set-url", "origin", "https://bitbucket.org/acme/widgets.git")

	cmdtest.Git(t, src, "commit", "--quiet", "--allow-empty", "-m", "B")
	cmdtest.Git(t, src, "push", "--quiet", bare, "main")
	t.Chdir(local)
	return &fixture{e: e, local: local, newest: cmdtest.Git(t, src, "rev-parse", "HEAD")}
}

func (fx *fixture) stubMain() {
	fx.e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets"), httpmock.StringResponse(`{"mainbranch":{"name":"main"}}`))
}

func run(fx *fixture, args ...string) error {
	return cmdtest.RunArgs(root.NewCmdRoot(fx.e.Factory), append([]string{"repo", "sync"}, args...)...)
}

func TestSyncCurrentDefaultBranch(t *testing.T) {
	fx := setup(t)
	fx.e.TTY()
	fx.stubMain()
	if err := run(fx); err != nil {
		t.Fatalf("%v\n%s", err, fx.e.Stderr.String())
	}
	if got := cmdtest.Git(t, fx.local, "rev-parse", "main"); got != fx.newest {
		t.Errorf("main = %s, want %s", got, fx.newest)
	}
	if got := fx.e.Stdout.String(); got != "✓ Synced the \"main\" branch from \"acme/widgets\" to local repository\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestSyncBranchNotCheckedOut(t *testing.T) {
	fx := setup(t)
	cmdtest.Git(t, fx.local, "checkout", "--quiet", "-b", "work")
	fx.stubMain()
	if err := run(fx); err != nil {
		t.Fatalf("%v\n%s", err, fx.e.Stderr.String())
	}
	if got := cmdtest.Git(t, fx.local, "rev-parse", "main"); got != fx.newest {
		t.Errorf("main = %s, want %s", got, fx.newest)
	}
	if got := cmdtest.Git(t, fx.local, "branch", "--show-current"); got != "work" {
		t.Errorf("switched branch to %q", got)
	}
}

func TestSyncDivergedNeedsForce(t *testing.T) {
	fx := setup(t)
	cmdtest.Git(t, fx.local, "commit", "--quiet", "--allow-empty", "-m", "local only")
	fx.stubMain()
	err := run(fx)
	if want := "can't sync because there are diverging changes; use `--force` to overwrite the local branch"; err == nil || err.Error() != want {
		t.Fatalf("err = %v", err)
	}
	if err := run(fx, "-b", "main", "--force"); err != nil {
		t.Fatalf("%v\n%s", err, fx.e.Stderr.String())
	}
	if got := cmdtest.Git(t, fx.local, "rev-parse", "main"); got != fx.newest {
		t.Errorf("main = %s, want reset to %s", got, fx.newest)
	}
}

func TestSyncErrors(t *testing.T) {
	t.Run("destination repository", func(t *testing.T) {
		fx := setup(t)
		err := run(fx, "monalisa/widgets")
		want := "Bitbucket's API can't sync a fork; run `bb repo sync` inside a clone of it to sync your local branch"
		if err == nil || err.Error() != want {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("source without a remote", func(t *testing.T) {
		fx := setup(t)
		err := run(fx, "-s", "other/widgets", "-b", "main")
		if want := "no git remote points to other/widgets"; err == nil || err.Error() != want {
			t.Errorf("err = %v", err)
		}
	})
}
