package browse_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

const base = "https://bitbucket.org/acme/widgets"

func setup(t *testing.T) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	return e
}

func stubMain(e *cmdtest.Env) {
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets"),
		httpmock.StringResponse(`{"slug":"widgets","mainbranch":{"name":"main"},"project":{"key":"WID"},"workspace":{"slug":"acme"}}`))
}

func opened(t *testing.T, e *cmdtest.Env, args ...string) string {
	t.Helper()
	if err := cmdtest.RunArgs(root.NewCmdRoot(e.Factory), append([]string{"browse", "-R", "acme/widgets"}, args...)...); err != nil {
		t.Fatal(err)
	}
	if len(e.Browser.URLs) != 1 {
		t.Fatalf("opened %v", e.Browser.URLs)
	}
	return e.Browser.URLs[0]
}

func TestBrowseNoAPI(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{nil, base},
		{[]string{"12"}, base + "/pull-requests/12"},
		{[]string{"0123456789abcdef0123456789abcdef01234567"}, base + "/commits/0123456789abcdef0123456789abcdef01234567"},
		{[]string{"-c=abc1234"}, base + "/commits/abc1234"},
		{[]string{"-b", "develop"}, base + "/src/develop"},
		{[]string{"-b", "develop", "main.go:12"}, base + "/src/develop/main.go#lines-12"},
		{[]string{"-b", "develop", "main.go:10-20"}, base + "/src/develop/main.go#lines-10:20"},
		{[]string{"-b", "develop", "--blame", "main.go"}, base + "/annotate/develop/main.go"},
		{[]string{"-s"}, base + "/admin"},
		{[]string{"-a"}, base + "/pipelines"},
		{[]string{"-r"}, base + "/downloads"},
	}
	for _, tt := range tests {
		t.Run(filepath.Join(tt.args...), func(t *testing.T) {
			e := setup(t)
			t.Chdir(t.TempDir())
			if got := opened(t, e, tt.args...); got != tt.want {
				t.Errorf("opened %s, want %s", got, tt.want)
			}
		})
	}
}

func TestBrowsePathUsesMainBranch(t *testing.T) {
	e := setup(t)
	t.Chdir(t.TempDir())
	stubMain(e)
	if got := opened(t, e, "README.md"); got != base+"/src/main/README.md" {
		t.Errorf("opened %s", got)
	}
}

func TestBrowseProject(t *testing.T) {
	e := setup(t)
	t.Chdir(t.TempDir())
	stubMain(e)
	if got := opened(t, e, "-p"); got != "https://bitbucket.org/acme/workspace/projects/WID" {
		t.Errorf("opened %s", got)
	}
}

func TestBrowseRelativePathAndLastCommit(t *testing.T) {
	e := setup(t)
	dir := e.GitRepo(t, "origin git@bitbucket.org:acme/widgets.git")
	cmdtest.Git(t, dir, "commit", "--quiet", "--allow-empty", "-m", "init")
	head := cmdtest.Git(t, dir, "rev-parse", "HEAD")
	if err := os.MkdirAll(filepath.Join(dir, "pkg"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Join(dir, "pkg"))

	if err := cmdtest.RunArgs(root.NewCmdRoot(e.Factory), "browse", "-b", "main", "util.go"); err != nil {
		t.Fatal(err)
	}
	if err := cmdtest.RunArgs(root.NewCmdRoot(e.Factory), "browse", "-c"); err != nil {
		t.Fatal(err)
	}
	want := []string{base + "/src/main/pkg/util.go", base + "/commits/" + head}
	if len(e.Browser.URLs) != 2 || e.Browser.URLs[0] != want[0] || e.Browser.URLs[1] != want[1] {
		t.Errorf("opened %v, want %v", e.Browser.URLs, want)
	}
}

func TestBrowseNoBrowser(t *testing.T) {
	e := setup(t)
	t.Chdir(t.TempDir())
	if err := cmdtest.RunArgs(root.NewCmdRoot(e.Factory), "browse", "-R", "acme/widgets", "-n", "12"); err != nil {
		t.Fatal(err)
	}
	if len(e.Browser.URLs) != 0 {
		t.Errorf("opened %v", e.Browser.URLs)
	}
	if got := e.Stdout.String(); got != base+"/pull-requests/12\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestBrowseTTYMessage(t *testing.T) {
	e := setup(t).TTY()
	t.Chdir(t.TempDir())
	opened(t, e, "12")
	if got := e.Stderr.String(); got != "Opening bitbucket.org/acme/widgets/pull-requests/12 in your browser.\n" {
		t.Errorf("stderr = %q", got)
	}
}

func TestBrowseWikiRemoved(t *testing.T) {
	e := setup(t)
	t.Chdir(t.TempDir())
	err := cmdtest.RunArgs(root.NewCmdRoot(e.Factory), "browse", "-R", "acme/widgets", "--wiki")
	if want := "Bitbucket Cloud removed wikis on 20 August 2026"; err == nil || err.Error() != want {
		t.Errorf("err = %v", err)
	}
}
