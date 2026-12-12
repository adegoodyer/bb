package checkout_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

type fixture struct {
	e       *cmdtest.Env
	work    string
	commits map[string]string // "repo:branch" -> commit hash
}

// setup creates bare repos acme/widgets (main, fix-thing) and monalisa/widgets
// (main, feature), redirects bitbucket.org to them, and clones acme/widgets.
func setup(t *testing.T) *fixture {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	remotes := t.TempDir()
	fx := &fixture{e: e, commits: map[string]string{}}
	fx.makeBare(t, remotes, "acme/widgets", "fix-thing")
	fx.makeBare(t, remotes, "monalisa/widgets", "feature")
	base := "file://" + remotes + "/"
	cmdtest.Git(t, remotes, "config", "--global", "url."+base+".insteadOf", "https://bitbucket.org/")
	parent := t.TempDir()
	cmdtest.Git(t, parent, "clone", "--quiet", "https://bitbucket.org/acme/widgets.git", "work")
	fx.work = filepath.Join(parent, "work")
	// Clone stores the rewritten file:// URL; point origin back at bitbucket.org.
	cmdtest.Git(t, fx.work, "remote", "set-url", "origin", "https://bitbucket.org/acme/widgets.git")
	t.Chdir(fx.work)
	return fx
}

func (fx *fixture) makeBare(t *testing.T, root, name, branch string) {
	t.Helper()
	src := t.TempDir()
	cmdtest.Git(t, src, "init", "--quiet")
	commit := func(file string) string {
		if err := os.WriteFile(filepath.Join(src, file), []byte(name+file), 0o644); err != nil {
			t.Fatal(err)
		}
		cmdtest.Git(t, src, "add", ".")
		cmdtest.Git(t, src, "commit", "--quiet", "-m", file)
		return cmdtest.Git(t, src, "rev-parse", "HEAD")
	}
	fx.commits[name+":main"] = commit("README.md")
	cmdtest.Git(t, src, "checkout", "--quiet", "-b", branch)
	fx.commits[name+":"+branch] = commit(branch + ".txt")
	cmdtest.Git(t, src, "checkout", "--quiet", "main")
	if name == "monalisa/widgets" {
		fx.commits[name+":main"] = commit("fork-main.txt")
	}
	cmdtest.Git(t, src, "clone", "--quiet", "--bare", src, filepath.Join(root, name+".git"))
}

func (fx *fixture) stubPR(headRepo, headBranch string) {
	fx.e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pullrequests/12"), httpmock.StringResponse(fmt.Sprintf(
		`{"id":12,"source":{"branch":{"name":%q},"commit":{"hash":%q},"repository":{"full_name":%q}},
		  "destination":{"branch":{"name":"main"},"repository":{"full_name":"acme/widgets"}}}`,
		headBranch, fx.commits[headRepo+":"+headBranch][:12], headRepo)))
}

func (fx *fixture) checkout(t *testing.T, args string) {
	t.Helper()
	if err := cmdtest.Run(root.NewCmdRoot(fx.e.Factory), "pr checkout 12 "+args); err != nil {
		t.Fatalf("%v\nstderr:\n%s", err, fx.e.Stderr.String())
	}
}

func gitOut(t *testing.T, args ...string) string {
	t.Helper()
	out, _ := exec.Command("git", args...).Output()
	return strings.TrimSpace(string(out))
}

func TestCheckoutNewBranch(t *testing.T) {
	fx := setup(t)
	fx.stubPR("acme/widgets", "fix-thing")

	fx.checkout(t, "")

	if got := gitOut(t, "branch", "--show-current"); got != "fix-thing" {
		t.Errorf("current branch = %q", got)
	}
	if got := gitOut(t, "rev-parse", "HEAD"); got != fx.commits["acme/widgets:fix-thing"] {
		t.Errorf("HEAD = %s", got)
	}
	if gitOut(t, "config", "branch.fix-thing.remote") != "origin" || gitOut(t, "config", "branch.fix-thing.merge") != "refs/heads/fix-thing" {
		t.Errorf("branch does not track origin/fix-thing")
	}
}

func TestCheckoutExistingBranchFastForwards(t *testing.T) {
	fx := setup(t)
	cmdtest.Git(t, fx.work, "branch", "fix-thing", "main")
	fx.stubPR("acme/widgets", "fix-thing")

	fx.checkout(t, "")

	if got := gitOut(t, "rev-parse", "HEAD"); got != fx.commits["acme/widgets:fix-thing"] {
		t.Errorf("HEAD = %s, want fast-forward to PR head", got)
	}
}

func TestCheckoutForceResetsDivergedBranch(t *testing.T) {
	fx := setup(t)
	cmdtest.Git(t, fx.work, "checkout", "--quiet", "-b", "fix-thing")
	cmdtest.Git(t, fx.work, "commit", "--quiet", "--allow-empty", "-m", "local only")
	cmdtest.Git(t, fx.work, "checkout", "--quiet", "main")
	fx.stubPR("acme/widgets", "fix-thing")

	if err := cmdtest.Run(root.NewCmdRoot(fx.e.Factory), "pr checkout 12"); err == nil {
		t.Fatal("expected a non-fast-forward error without --force")
	}
	fx.stubPR("acme/widgets", "fix-thing")
	fx.checkout(t, "--force")

	if got := gitOut(t, "rev-parse", "HEAD"); got != fx.commits["acme/widgets:fix-thing"] {
		t.Errorf("HEAD = %s, want reset to PR head", got)
	}
}

func TestCheckoutBranchNameAndDetach(t *testing.T) {
	t.Run("-b", func(t *testing.T) {
		fx := setup(t)
		fx.stubPR("acme/widgets", "fix-thing")
		fx.checkout(t, "-b review-12")
		if got := gitOut(t, "branch", "--show-current"); got != "review-12" {
			t.Errorf("current branch = %q", got)
		}
	})
	t.Run("--detach", func(t *testing.T) {
		fx := setup(t)
		fx.stubPR("acme/widgets", "fix-thing")
		fx.checkout(t, "--detach")
		if got := gitOut(t, "branch", "--show-current"); got != "" {
			t.Errorf("not detached: on %q", got)
		}
		if got := gitOut(t, "rev-parse", "HEAD"); got != fx.commits["acme/widgets:fix-thing"] {
			t.Errorf("HEAD = %s", got)
		}
	})
}

func TestCheckoutFork(t *testing.T) {
	fx := setup(t)
	fx.stubPR("monalisa/widgets", "feature")

	fx.checkout(t, "")

	if got := gitOut(t, "branch", "--show-current"); got != "feature" {
		t.Errorf("current branch = %q", got)
	}
	if got := gitOut(t, "rev-parse", "HEAD"); got != fx.commits["monalisa/widgets:feature"] {
		t.Errorf("HEAD = %s", got)
	}
	if got := gitOut(t, "config", "branch.feature.remote"); got != "https://bitbucket.org/monalisa/widgets.git" {
		t.Errorf("branch.feature.remote = %q", got)
	}
	if got := gitOut(t, "config", "branch.feature.merge"); got != "refs/heads/feature" {
		t.Errorf("branch.feature.merge = %q", got)
	}
}

func TestCheckoutForkMainBranchGetsWorkspacePrefix(t *testing.T) {
	fx := setup(t)
	fx.stubPR("monalisa/widgets", "main")
	fx.e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets"), httpmock.StringResponse(`{"mainbranch":{"name":"main"}}`))

	fx.checkout(t, "")

	if got := gitOut(t, "branch", "--show-current"); got != "monalisa-main" {
		t.Errorf("current branch = %q", got)
	}
	if got := gitOut(t, "rev-parse", "HEAD"); got != fx.commits["monalisa/widgets:main"] {
		t.Errorf("HEAD = %s", got)
	}
}
