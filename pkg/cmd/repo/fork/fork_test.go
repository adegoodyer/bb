package fork_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/pr/prtest"
	"github.com/adegoodyer/bb/pkg/cmd/repo/fork"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

func forkJSON(ws, slug string) string {
	return `{"slug":"` + slug + `","full_name":"` + ws + `/` + slug + `","workspace":{"slug":"` + ws + `"},` +
		`"parent":{"full_name":"acme/widgets"},"links":{"html":{"href":"https://bitbucket.org/` + ws + `/` + slug + `"}}}`
}

func setup(t *testing.T) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	t.Setenv("BB_WORKSPACE", "monalisa")
	return e
}

func run(e *cmdtest.Env, args ...string) error {
	return cmdtest.RunArgs(root.NewCmdRoot(e.Factory), append([]string{"repo", "fork"}, args...)...)
}

func TestForkBody(t *testing.T) {
	tests := []struct {
		args []string
		want map[string]any
		ws   string
	}{
		{[]string{"acme/widgets"}, map[string]any{"workspace": map[string]any{"slug": "monalisa"}}, "monalisa"},
		{[]string{"acme/widgets", "--workspace", "team", "--fork-name", "widgets2"}, map[string]any{"workspace": map[string]any{"slug": "team"}, "name": "widgets2"}, "team"},
		{[]string{"acme/widgets", "--org", "team"}, map[string]any{"workspace": map[string]any{"slug": "team"}}, "team"},
	}
	for _, tt := range tests {
		t.Run(tt.ws, func(t *testing.T) {
			e := setup(t)
			t.Chdir(t.TempDir())
			var body map[string]any
			e.HTTP.Register(httpmock.REST("POST", "repositories/acme/widgets/forks"), prtest.Capture(&body, forkJSON(tt.ws, "widgets")))
			if err := run(e, tt.args...); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(body, tt.want) {
				t.Errorf("POST body = %v", body)
			}
			if got := e.Stdout.String(); got != "https://bitbucket.org/"+tt.ws+"/widgets\n" {
				t.Errorf("stdout = %q", got)
			}
		})
	}
}

func TestForkRemoteInClone(t *testing.T) {
	e := setup(t).TTY()
	dir := e.GitRepo(t, "origin https://bitbucket.org/acme/widgets.git")
	e.HTTP.Register(httpmock.REST("POST", "repositories/acme/widgets/forks"), httpmock.StringResponse(forkJSON("monalisa", "widgets")))

	if err := run(e, "--remote"); err != nil {
		t.Fatal(err)
	}
	if got := cmdtest.Git(t, dir, "config", "remote.upstream.url"); got != "https://bitbucket.org/acme/widgets.git" {
		t.Errorf("upstream = %q", got)
	}
	if got := cmdtest.Git(t, dir, "config", "remote.origin.url"); got != "https://bitbucket.org/monalisa/widgets.git" {
		t.Errorf("origin = %q", got)
	}
	if got := cmdtest.Git(t, dir, "config", "remote.upstream.bb-resolved"); got != "base" {
		t.Errorf("upstream not set as default: %q", got)
	}
	want := "✓ Created fork monalisa/widgets\n✓ Renamed remote origin to upstream\n✓ Added remote origin\n"
	if got := e.Stderr.String(); got != want {
		t.Errorf("stderr = %q", got)
	}
}

func TestForkRemoteName(t *testing.T) {
	e := setup(t)
	dir := e.GitRepo(t, "origin https://bitbucket.org/acme/widgets.git")
	e.HTTP.Register(httpmock.REST("POST", "repositories/acme/widgets/forks"), httpmock.StringResponse(forkJSON("monalisa", "widgets")))

	if err := run(e, "--remote", "--remote-name", "fork"); err != nil {
		t.Fatal(err)
	}
	if got := cmdtest.Git(t, dir, "config", "remote.origin.url"); got != "https://bitbucket.org/acme/widgets.git" {
		t.Errorf("origin changed: %q", got)
	}
	if got := cmdtest.Git(t, dir, "config", "remote.fork.url"); got != "https://bitbucket.org/monalisa/widgets.git" {
		t.Errorf("fork = %q", got)
	}
}

func init() { fork.ReadyDelay = 0 }

const notReady = `{"type":"error","error":{"message":"Repository currently not available."}}`

func TestForkClone(t *testing.T) {
	e := setup(t)
	remotes := t.TempDir()
	for _, name := range []string{"acme/widgets", "monalisa/widgets"} {
		src := t.TempDir()
		cmdtest.Git(t, src, "init", "--quiet")
		cmdtest.Git(t, src, "commit", "--quiet", "--allow-empty", "-m", "init")
		cmdtest.Git(t, src, "clone", "--quiet", "--bare", src, filepath.Join(remotes, name+".git"))
	}
	cmdtest.Git(t, remotes, "config", "--global", "url.file://"+remotes+"/.insteadOf", "https://bitbucket.org/")
	t.Chdir(t.TempDir())
	e.HTTP.Register(httpmock.REST("POST", "repositories/acme/widgets/forks"), httpmock.StringResponse(forkJSON("monalisa", "widgets")))
	// Bitbucket creates forks in the background: the first check finds it not ready.
	e.HTTP.Register(httpmock.REST("GET", "repositories/monalisa/widgets"), httpmock.StatusStringResponse(403, notReady))
	e.HTTP.Register(httpmock.REST("GET", "repositories/monalisa/widgets"), httpmock.StringResponse(forkJSON("monalisa", "widgets")))

	if err := run(e, "acme/widgets", "--clone"); err != nil {
		t.Fatalf("%v\n%s", err, e.Stderr.String())
	}
	if _, err := os.Stat("widgets/.git"); err != nil {
		t.Fatalf("not cloned: %v", err)
	}
	if got := cmdtest.Git(t, "widgets", "config", "remote.origin.url"); got != "https://bitbucket.org/monalisa/widgets.git" {
		t.Errorf("origin = %q", got)
	}
	if got := cmdtest.Git(t, "widgets", "config", "remote.upstream.url"); got != "https://bitbucket.org/acme/widgets.git" {
		t.Errorf("upstream = %q", got)
	}
}

func TestForkPrompts(t *testing.T) {
	t.Run("in a clone", func(t *testing.T) {
		e := setup(t).TTY()
		e.GitRepo(t, "origin https://bitbucket.org/acme/widgets.git")
		e.HTTP.Register(httpmock.REST("POST", "repositories/acme/widgets/forks"), httpmock.StringResponse(forkJSON("monalisa", "widgets")))
		e.Prompter.RegisterConfirm("Would you like to add a remote for the fork?", func(_ string, _ bool) (bool, error) { return false, nil })
		if err := run(e); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("outside a clone", func(t *testing.T) {
		e := setup(t).TTY()
		t.Chdir(t.TempDir())
		e.HTTP.Register(httpmock.REST("POST", "repositories/acme/widgets/forks"), httpmock.StringResponse(forkJSON("monalisa", "widgets")))
		e.Prompter.RegisterConfirm("Would you like to clone the fork?", func(_ string, _ bool) (bool, error) { return false, nil })
		if err := run(e, "acme/widgets"); err != nil {
			t.Fatal(err)
		}
	})
}

func TestForkCloneGivesUpWhenNeverReady(t *testing.T) {
	e := setup(t)
	t.Chdir(t.TempDir())
	e.HTTP.Register(httpmock.REST("POST", "repositories/acme/widgets/forks"), httpmock.StringResponse(forkJSON("monalisa", "widgets")))
	for i := 0; i < 15; i++ {
		e.HTTP.Register(httpmock.REST("GET", "repositories/monalisa/widgets"), httpmock.StatusStringResponse(403, notReady))
	}
	err := run(e, "acme/widgets", "--clone")
	want := "fork monalisa/widgets was created but isn't ready to clone yet; try: bb repo clone monalisa/widgets"
	if err == nil || err.Error() != want {
		t.Errorf("err = %v\nwant %s", err, want)
	}
}
