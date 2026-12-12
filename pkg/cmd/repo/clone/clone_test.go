package clone_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

// setup redirects bitbucket.org git URLs to local bare repos for acme/widgets and
// upstream/widgets, and chdirs into an empty directory.
func setup(t *testing.T) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	remotes := t.TempDir()
	for _, name := range []string{"acme/widgets", "upstream/widgets"} {
		makeBare(t, filepath.Join(remotes, name+".git"))
	}
	base := "file://" + remotes + "/"
	cmdtest.Git(t, remotes, "config", "--global", "url."+base+".insteadOf", "https://bitbucket.org/")
	cmdtest.Git(t, remotes, "config", "--global", "--add", "url."+base+".insteadOf", "git@bitbucket.org:")
	t.Chdir(t.TempDir())
	return e
}

func makeBare(t *testing.T, path string) {
	t.Helper()
	work := t.TempDir()
	cmdtest.Git(t, work, "init", "--quiet")
	if err := os.WriteFile(filepath.Join(work, "README.md"), []byte("hi\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmdtest.Git(t, work, "add", ".")
	cmdtest.Git(t, work, "commit", "--quiet", "-m", "init")
	cmdtest.Git(t, work, "clone", "--quiet", "--bare", work, path)
}

func stubRepo(e *cmdtest.Env, fullName, parent string) {
	ws, slug, _ := strings.Cut(fullName, "/")
	body := `{"slug":"` + slug + `","full_name":"` + fullName + `","workspace":{"slug":"` + ws + `"}`
	if parent != "" {
		body += `,"parent":{"full_name":"` + parent + `"}`
	}
	e.HTTP.Register(httpmock.REST("GET", "repositories/"+fullName), httpmock.StringResponse(body+"}"))
}

func gitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, _ := cmd.Output()
	return strings.TrimSpace(string(out))
}

func clone(t *testing.T, e *cmdtest.Env, args string) {
	t.Helper()
	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "repo clone "+args); err != nil {
		t.Fatalf("%v\nstderr:\n%s", err, e.Stderr.String())
	}
}

func TestCloneHTTPS(t *testing.T) {
	e := setup(t)
	stubRepo(e, "acme/widgets", "")

	clone(t, e, "acme/widgets")

	if got := gitOut(t, "widgets", "config", "remote.origin.url"); got != "https://bitbucket.org/acme/widgets.git" {
		t.Errorf("origin = %q", got)
	}
	if _, err := os.Stat("widgets/README.md"); err != nil {
		t.Errorf("not cloned: %v", err)
	}
}

func TestCloneSSHProtocolFromConfig(t *testing.T) {
	e := setup(t)
	cfg, _ := config.Load(e.ConfigDir, e.Keyring)
	_ = cfg.Set("git_protocol", "ssh")
	_ = cfg.Write()
	stubRepo(e, "acme/widgets", "")

	clone(t, e, "acme/widgets")

	if got := gitOut(t, "widgets", "config", "remote.origin.url"); got != "git@bitbucket.org:acme/widgets.git" {
		t.Errorf("origin = %q", got)
	}
}

func TestCloneIntoDirectoryWithGitFlags(t *testing.T) {
	e := setup(t)
	stubRepo(e, "acme/widgets", "")

	clone(t, e, "acme/widgets mydir -- --depth 1 --no-tags")

	if got := gitOut(t, "mydir", "rev-parse", "--is-shallow-repository"); got != "true" {
		t.Errorf("--depth not passed to git (is-shallow = %q)", got)
	}
}

func TestCloneFullURLKeepsItsProtocol(t *testing.T) {
	e := setup(t)
	stubRepo(e, "acme/widgets", "")

	clone(t, e, "git@bitbucket.org:acme/widgets.git")

	if got := gitOut(t, "widgets", "config", "remote.origin.url"); got != "git@bitbucket.org:acme/widgets.git" {
		t.Errorf("origin = %q", got)
	}
}

func TestCloneForkAddsUpstreamAsDefault(t *testing.T) {
	tests := []struct{ flags, remote string }{
		{"", "upstream"},
		{" --upstream-remote-name parent", "parent"},
		{" --upstream-remote-name @owner", "upstream"},
	}
	for _, tt := range tests {
		t.Run(tt.flags, func(t *testing.T) {
			e := setup(t)
			stubRepo(e, "acme/widgets", "upstream/widgets")

			clone(t, e, "acme/widgets"+tt.flags)

			if got := gitOut(t, "widgets", "config", "remote."+tt.remote+".url"); got != "https://bitbucket.org/upstream/widgets.git" {
				t.Errorf("%s = %q", tt.remote, got)
			}
			if got := gitOut(t, "widgets", "config", "remote."+tt.remote+".bb-resolved"); got != "base" {
				t.Errorf("%s not set as default (bb-resolved = %q)", tt.remote, got)
			}
			if got := gitOut(t, "widgets", "rev-parse", "--verify", "--quiet", "refs/remotes/"+tt.remote+"/main"); got == "" {
				t.Errorf("%s was not fetched", tt.remote)
			}
		})
	}
}

func TestCloneForkNoUpstream(t *testing.T) {
	e := setup(t)
	stubRepo(e, "acme/widgets", "upstream/widgets")

	clone(t, e, "acme/widgets --no-upstream")

	if got := gitOut(t, "widgets", "remote"); got != "origin" {
		t.Errorf("remotes = %q", got)
	}
}
