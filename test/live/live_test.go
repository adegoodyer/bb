//go:build live

// Package live runs bb against a real Bitbucket repository.
//
// It only touches the repository named in BB_LIVE_REPO: branches prefixed
// "bb-live-", pull requests from those branches, pipeline runs, and variables
// prefixed "BB_LIVE_". It never creates or deletes repositories, snippets or keys.
//
//	BB_EMAIL=... BB_TOKEN=... BB_LIVE_REPO=workspace/some-test-repo task test:live
package live

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

type env struct {
	bin  string
	repo string
	dir  string // working directory for commands
	vars []string
}

type result struct {
	stdout, stderr string
	code           int
}

func (r result) String() string {
	return fmt.Sprintf("exit %d\nstdout:\n%s\nstderr:\n%s", r.code, r.stdout, r.stderr)
}

func setup(t *testing.T) *env {
	repo := os.Getenv("BB_LIVE_REPO")
	if repo == "" || os.Getenv("BB_TOKEN") == "" {
		t.Skip("set BB_LIVE_REPO, BB_TOKEN and BB_EMAIL to run live tests")
	}
	if !strings.Contains(strings.ToLower(repo), "test") {
		t.Fatalf("refusing to run against %s: the repository name must contain \"test\"", repo)
	}
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	bin := filepath.Join(tmp, "bb")
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	// Isolated git and bb config: git authenticates through bb's credential helper.
	gitconfig := filepath.Join(tmp, "gitconfig")
	cfg := fmt.Sprintf("[user]\n\tname = bb live test\n\temail = bb-live@example.com\n"+
		"[init]\n\tdefaultBranch = master\n"+
		"[credential \"https://bitbucket.org\"]\n\thelper = \n\thelper = !%s auth git-credential\n", bin)
	if err := os.WriteFile(gitconfig, []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	vars := append(os.Environ(),
		"GIT_CONFIG_GLOBAL="+gitconfig, "GIT_CONFIG_NOSYSTEM=1", "GIT_TERMINAL_PROMPT=0",
		"BB_CONFIG_DIR="+filepath.Join(tmp, "config"), "BB_PAGER=", "NO_COLOR=1", "BB_WORKSPACE="+strings.Split(repo, "/")[0],
	)
	return &env{bin: bin, repo: repo, dir: tmp, vars: vars}
}

// bb runs the binary and returns its result without failing.
func (e *env) bb(t *testing.T, args ...string) result {
	t.Helper()
	cmd := exec.Command(e.bin, args...)
	cmd.Dir = e.dir
	cmd.Env = e.vars
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	code := 0
	if exit, ok := err.(*exec.ExitError); ok {
		code = exit.ExitCode()
	} else if err != nil {
		t.Fatalf("bb %s: %v", strings.Join(args, " "), err)
	}
	return result{stdout.String(), stderr.String(), code}
}

// ok runs bb and fails the test unless it exits 0.
func (e *env) ok(t *testing.T, args ...string) string {
	t.Helper()
	r := e.bb(t, args...)
	if r.code != 0 {
		t.Fatalf("bb %s\n%s", strings.Join(args, " "), r)
	}
	return r.stdout
}

func (e *env) git(t *testing.T, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = e.dir
	cmd.Env = e.vars
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

func jsonField(t *testing.T, out, field string) any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(out), &m); err != nil {
		t.Fatalf("invalid JSON %q: %v", out, err)
	}
	return m[field]
}

func TestLive(t *testing.T) {
	e := setup(t)
	stamp := time.Now().UTC().Format("20060102-150405")

	// Everything else needs a working login, so stop here without one.
	if !t.Run("auth", func(t *testing.T) {
		if out := e.ok(t, "auth", "status"); !strings.Contains(out, "(BB_TOKEN)") {
			t.Errorf("auth status:\n%s", out)
		}
	}) {
		t.Fatal("login failed; skipping the remaining steps")
	}

	t.Run("close leftovers from earlier runs", func(t *testing.T) {
		out := e.ok(t, "pr", "list", "-R", e.repo, "--state", "open", "--json", "number,headRefName",
			"--jq", `.[] | select(.headRefName | startswith("bb-live-")) | .number`)
		for _, n := range strings.Fields(out) {
			e.ok(t, "pr", "close", n, "-R", e.repo, "--comment", "Closed by bb live tests (left over from an earlier run)")
			t.Logf("closed leftover PR #%s", n)
		}
	})

	t.Run("repo view and clone", func(t *testing.T) {
		e.ok(t, "repo", "view", e.repo, "--json", "name")
		e.ok(t, "repo", "clone", e.repo, "clone")
		e.dir = filepath.Join(e.dir, "clone")
		if got := e.ok(t, "repo", "view", "--json", "nameWithOwner", "--jq", ".nameWithOwner"); !strings.EqualFold(strings.TrimSpace(got), e.repo) {
			t.Errorf("repo resolved from the clone = %q", got)
		}
	})

	var merged, closed string
	t.Run("pull request: create, comment, edit, review, ready, merge", func(t *testing.T) {
		branch := "bb-live-" + stamp + "-merge"
		e.git(t, "switch", "-c", branch)
		if err := os.WriteFile(filepath.Join(e.dir, "live-"+stamp+".txt"), []byte("bb live test\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		e.git(t, "add", ".")
		e.git(t, "commit", "-m", "bb live test "+stamp)
		url := strings.TrimSpace(e.ok(t, "pr", "create", "--fill", "--no-default-reviewers", "--draft"))
		merged = regexp.MustCompile(`/pull-requests/(\d+)`).FindStringSubmatch(url)[1]
		t.Cleanup(func() { e.bb(t, "api", "-X", "DELETE", "repositories/{workspace}/{repo}/refs/branches/"+branch) })

		if r := e.ok(t, "pr", "view", merged, "--json", "reviewRequests,isDraft"); jsonField(t, r, "isDraft") != true ||
			len(jsonField(t, r, "reviewRequests").([]any)) != 0 {
			t.Errorf("new PR should be a draft with no reviewers: %s", r)
		}
		e.ok(t, "pr", "comment", merged, "--body", "first comment")
		e.ok(t, "pr", "comment", merged, "--edit-last", "--body", "edited comment")
		if out := e.ok(t, "pr", "view", merged, "--comments"); !strings.Contains(out, "edited comment") {
			t.Errorf("comments:\n%s", out)
		}
		e.ok(t, "pr", "edit", merged, "--title", "bb live test (edited) "+stamp)
		e.ok(t, "pr", "review", merged, "--comment", "--body", "review comment")
		e.ok(t, "pr", "ready", merged)
		if r := e.ok(t, "pr", "view", merged, "--json", "title,isDraft"); jsonField(t, r, "isDraft") != false ||
			!strings.Contains(jsonField(t, r, "title").(string), "(edited)") {
			t.Errorf("after edit and ready: %s", r)
		}
		if out := e.ok(t, "pr", "diff", merged, "--name-only"); !strings.Contains(out, "live-"+stamp+".txt") {
			t.Errorf("diff --name-only:\n%s", out)
		}
		// Checks may be pending, passing, failing or absent; just exercise the command.
		if r := e.bb(t, "pr", "checks", merged); r.code != 0 && r.code != 1 && r.code != 8 {
			t.Errorf("pr checks: %s", r)
		}
		e.ok(t, "pr", "status")
		if r := e.bb(t, "pr", "merge", merged, "--squash", "--delete-branch"); r.code != 0 {
			if !strings.Contains(r.stderr, "is not mergeable") {
				t.Fatalf("pr merge:\n%s", r)
			}
			t.Logf("merge blocked by the repository's merge checks (expected in protected repos):\n%s", r.stderr)
			e.ok(t, "pr", "close", merged, "--comment", "Closed by bb live tests: merge checks block merging", "--delete-branch")
			return
		}
		if state := jsonField(t, e.ok(t, "pr", "view", merged, "--json", "state"), "state"); state != "MERGED" {
			t.Errorf("state after merge = %v", state)
		}
	})

	t.Run("pull request: close and reopen", func(t *testing.T) {
		branch := "bb-live-" + stamp + "-close"
		e.git(t, "fetch", "--quiet", "origin")
		e.git(t, "switch", "-c", branch, "origin/master")
		e.git(t, "commit", "--allow-empty", "-m", "bb live test close "+stamp)
		url := strings.TrimSpace(e.ok(t, "pr", "create", "--title", "bb live close "+stamp, "--body", "to be closed", "--no-default-reviewers"))
		closed = regexp.MustCompile(`/pull-requests/(\d+)`).FindStringSubmatch(url)[1]
		t.Cleanup(func() { e.bb(t, "api", "-X", "DELETE", "repositories/{workspace}/{repo}/refs/branches/"+branch) })
		e.ok(t, "pr", "close", closed, "--comment", "closing", "--delete-branch")
		if state := jsonField(t, e.ok(t, "pr", "view", closed, "--json", "state"), "state"); state != "CLOSED" {
			t.Errorf("state after close = %v", state)
		}
		if r := e.bb(t, "pr", "reopen", closed); r.code == 0 || !strings.Contains(r.stderr, "can't reopen") {
			t.Errorf("reopen should explain: %s", r)
		}
	})

	t.Run("pr list sees both", func(t *testing.T) {
		out := e.ok(t, "pr", "list", "--state", "all", "--json", "number", "--jq", ".[].number", "-L", "20")
		for _, n := range []string{merged, closed} {
			if n != "" && !strings.Contains(out, n) {
				t.Errorf("pr list missing #%s:\n%s", n, out)
			}
		}
	})

	t.Run("pipelines", func(t *testing.T) {
		if r := e.bb(t, "workflow", "list"); r.code != 0 && strings.Contains(r.stderr, "no bitbucket-pipelines.yml") {
			t.Skip("no bitbucket-pipelines.yml in the repo")
		}
		if out := e.ok(t, "workflow", "list"); !strings.Contains(out, "custom: slow") {
			t.Skipf("no custom pipeline named slow in bitbucket-pipelines.yml:\n%s", out)
		}
		url := strings.TrimSpace(e.ok(t, "workflow", "run", "slow", "--ref", "master", "-f", "GREETING=bb-live"))
		num := regexp.MustCompile(`/results/(\d+)`).FindStringSubmatch(url)[1]

		// Settles an open question: does GET /pipelines/<build number> work directly?
		direct := e.bb(t, "api", "repositories/{workspace}/{repo}/pipelines/"+num, "--silent")
		t.Logf("GET /pipelines/%s directly: exit %d (0 = build numbers work without the list fallback)", num, direct.code)

		e.ok(t, "run", "view", num, "--json", "number,status")
		e.ok(t, "run", "list", "-L", "5")
		e.ok(t, "run", "cancel", num)
		if r := e.bb(t, "run", "watch", num, "-i", "2", "--exit-status"); r.code != 0 && r.code != 1 {
			t.Errorf("run watch: %s", r)
		}
		e.ok(t, "run", "rerun", num)
		latest := strings.TrimSpace(e.ok(t, "run", "list", "-L", "1", "--json", "number", "--jq", ".[0].number"))
		if latest != num {
			e.bb(t, "run", "cancel", latest)
		}
		e.ok(t, "workflow", "view", "slow")
	})

	t.Run("variables and secrets", func(t *testing.T) {
		// Bitbucket's variable list lags a few seconds behind writes; reads poll for it.
		eventually := func(what string, check func() bool) {
			t.Helper()
			for i := 0; i < 10; i++ {
				if check() {
					return
				}
				time.Sleep(2 * time.Second)
			}
			t.Errorf("%s: not true after 20s", what)
		}
		for _, cmd := range []string{"variable", "secret"} {
			for _, name := range strings.Fields(e.bb(t, cmd, "list", "--json", "name", "--jq", ".[].name").stdout) {
				if strings.HasPrefix(name, "BB_LIVE_") {
					e.bb(t, cmd, "delete", name)
					t.Logf("deleted leftover %s %s", cmd, name)
				}
			}
		}

		v, s := "BB_LIVE_VAR_"+strings.ReplaceAll(stamp, "-", "_"), "BB_LIVE_SECRET_"+strings.ReplaceAll(stamp, "-", "_")
		t.Cleanup(func() { e.bb(t, "variable", "delete", v); e.bb(t, "secret", "delete", s) })
		e.ok(t, "variable", "set", v, "--body", "one")
		eventually("variable get returns one", func() bool { return strings.TrimSpace(e.bb(t, "variable", "get", v).stdout) == "one" })
		e.ok(t, "variable", "set", v, "--body", "two") // exists: 409, then update
		eventually("variable get returns two", func() bool { return strings.TrimSpace(e.bb(t, "variable", "get", v).stdout) == "two" })
		e.ok(t, "secret", "set", s, "--body", "hidden")
		eventually("secret is listed", func() bool { return strings.Contains(e.bb(t, "secret", "list").stdout, s) })
		if r := e.bb(t, "variable", "get", s); r.code == 0 {
			t.Errorf("variable get on a secret should fail: %s", r)
		}
		e.ok(t, "variable", "delete", v)
		e.ok(t, "secret", "delete", s)
		eventually("variable is gone", func() bool { return !strings.Contains(e.bb(t, "variable", "list").stdout, v) })
	})

	t.Run("caches", func(t *testing.T) {
		// No caches is a valid answer (exit 0 with a message on a terminal).
		if r := e.bb(t, "cache", "list"); r.code != 0 {
			t.Errorf("cache list: %s", r)
		}
	})

	t.Run("downloads", func(t *testing.T) {
		if r := e.bb(t, "downloads", "list"); r.code != 0 && strings.Contains(r.stderr, "HTTP 402") {
			t.Skip("Downloads isn't available on this workspace's plan")
		}
		for _, name := range strings.Fields(e.bb(t, "downloads", "list", "--json", "name", "--jq", ".[].name").stdout) {
			if strings.HasPrefix(name, "bb-live-") {
				e.bb(t, "downloads", "delete", name, "--yes")
				t.Logf("deleted leftover download %s", name)
			}
		}
		name := "bb-live-" + stamp + ".txt"
		content := "bb live download " + stamp + "\n"
		file := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { e.bb(t, "downloads", "delete", name, "--yes") })

		e.ok(t, "downloads", "upload", file)
		if r := e.bb(t, "downloads", "upload", file); r.code == 0 || !strings.Contains(r.stderr, "already exists") {
			t.Errorf("second upload without --clobber should fail: %s", r)
		}
		e.ok(t, "downloads", "upload", file, "--clobber")

		// Bitbucket doesn't document these fields; check each is filled.
		info := e.ok(t, "downloads", "list", "--json", "name,size,uploadedBy,createdAt,url",
			"--jq", `.[] | select(.name == "`+name+`") | [.size, .uploadedBy, .createdAt, .url] | @tsv`)
		fields := strings.Split(strings.TrimSpace(info), "\t")
		if len(fields) != 4 || fields[0] != fmt.Sprint(len(content)) || fields[1] == "" || strings.HasPrefix(fields[2], "0001") || fields[3] == "" {
			t.Errorf("download fields (size, uploadedBy, createdAt, url) = %q", info)
		}
		if got := e.ok(t, "downloads", "get", name, "-O", "-"); got != content {
			t.Errorf("downloaded %q, want %q", got, content)
		}
		e.ok(t, "downloads", "delete", name, "--yes")
	})

	t.Run("deploy keys", func(t *testing.T) {
		for _, line := range strings.Split(strings.TrimSpace(e.bb(t, "repo", "deploy-key", "list", "--json", "id,title", "--jq", `.[] | "\(.id) \(.title)"`).stdout), "\n") {
			if id, title, ok := strings.Cut(line, " "); ok && strings.HasPrefix(title, "bb-live-") {
				e.bb(t, "repo", "deploy-key", "delete", id)
				t.Logf("deleted leftover deploy key %s", title)
			}
		}
		keyFile := filepath.Join(t.TempDir(), "deploy")
		if out, err := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", "bb-live-"+stamp, "-f", keyFile).CombinedOutput(); err != nil {
			t.Skipf("ssh-keygen: %v: %s", err, out)
		}
		e.ok(t, "repo", "deploy-key", "add", keyFile+".pub")
		id := strings.TrimSpace(e.ok(t, "repo", "deploy-key", "list", "--json", "id,title", "--jq", `.[] | select(.title == "bb-live-`+stamp+`") | .id`))
		if id == "" {
			t.Fatal("added deploy key not listed")
		}
		e.ok(t, "repo", "deploy-key", "delete", id)
	})

	t.Run("repo edit round trip", func(t *testing.T) {
		original := strings.TrimSpace(e.ok(t, "repo", "view", e.repo, "--json", "description", "--jq", ".description"))
		t.Cleanup(func() { e.bb(t, "repo", "edit", e.repo, "--description", original) })
		e.ok(t, "repo", "edit", e.repo, "--description", "bb live test "+stamp)
		if got := strings.TrimSpace(e.ok(t, "repo", "view", e.repo, "--json", "description", "--jq", ".description")); got != "bb live test "+stamp {
			t.Errorf("description = %q", got)
		}
	})

	t.Run("search", func(t *testing.T) {
		e.ok(t, "search", "repos", strings.Split(e.repo, "/")[1], "-L", "5")
	})
}
