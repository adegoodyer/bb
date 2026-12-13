//go:build live

package live

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// Two made-up accounts. One is kept active, so every command below also has to
// pick the real account from the workspace it acts on.
const (
	decoy      = "Decoy (decoy@example.com)"
	otherDecoy = "Octocat (octocat@example.com)"
)

// login replaces BB_TOKEN with stored accounts in e's temporary config.
func (e *env) login(t *testing.T) {
	ws := strings.Split(e.repo, "/")[0]
	email, token := e.email, e.token
	e.secrets = append(e.secrets, token)
	e.vars = slices.DeleteFunc(slices.Clone(e.vars), func(v string) bool {
		name, _, _ := strings.Cut(v, "=")
		return slices.Contains([]string{"BB_TOKEN", "BB_EMAIL", "BB_WORKSPACE", "BB_REPO"}, name)
	})
	config := filepath.Join(e.dir, "config")
	e.vars = append(e.vars, "BB_CONFIG_DIR="+config)
	if err := os.MkdirAll(config, 0o700); err != nil {
		t.Fatal(err)
	}
	hosts := `bitbucket.org:
    active: decoy@example.com
    accounts:
        - {user: Decoy, email: decoy@example.com, token: made-up, workspaces: [bb-live-nowhere]}
        - {user: Octocat, email: octocat@example.com, token: made-up}
`
	if err := os.WriteFile(filepath.Join(config, "hosts.yml"), []byte(hosts), 0o600); err != nil {
		t.Fatal(err)
	}

	// --insecure-storage keeps the token out of the real keyring.
	for range 2 { // the second time replaces the account rather than adding another
		r := e.term(t, "auth", "login", "--insecure-storage")
		r.choose("What is your preferred protocol for Git operations on this host?", "HTTPS (default)", "HTTPS (default)")
		r.input("Atlassian account email:", "", email)
		r.password("Paste your API token:", token)
		if r.expectAny("Which workspace should be the default?", "Logged in as") == 0 {
			r.pos = 0
			r.choose("Which workspace should be the default?", "", ws)
			r.expect("Logged in as")
		}
		if out := r.exit(0); strings.Contains(out, token) {
			t.Fatal("bb auth login printed the token")
		}
	}

	r := e.term(t, "auth", "switch")
	options := r.choose("What account do you want to switch to?", "", decoy)
	if len(options) != 3 || !strings.HasSuffix(options[2], "("+email+") - active") {
		t.Errorf("accounts offered = %q", options)
	}
	r.exit(0)
	e.ok(t, "auth", "setup-git")
}

// eventually polls for something Bitbucket takes a while to show.
func eventually(t *testing.T, what string, check func() bool) {
	t.Helper()
	for range 30 {
		if check() {
			return
		}
		time.Sleep(2 * time.Second)
	}
	t.Fatalf("%s: still not true after a minute", what)
}

func wantEqual(t *testing.T, what, got, want string) {
	t.Helper()
	if got = strings.TrimSpace(got); got != want {
		t.Errorf("%s = %q, want %q", what, got, want)
	}
}

// TestPrompts answers bb's prompts in a terminal, against repositories it
// creates in BB_LIVE_REPO's workspace and deletes afterwards.
func TestPrompts(t *testing.T) {
	if os.Getenv("BB_LIVE_ACCOUNT") != "1" {
		t.Skip("set BB_LIVE_ACCOUNT=1 to create repositories in the workspace and answer bb's prompts")
	}
	admin := setup(t) // uses BB_TOKEN, for cleaning up
	e := setup(t)
	ws := strings.Split(e.repo, "/")[0]
	const prefix = "bb-live-test-prompts-"
	for _, name := range strings.Fields(admin.ok(t, "repo", "list", ws, "-L", "100", "--json", "name", "--jq", ".[].name")) {
		if strings.HasPrefix(name, prefix) {
			admin.ok(t, "repo", "delete", ws+"/"+name, "--yes")
			t.Logf("deleted leftover repo %s", name)
		}
	}
	first := prefix + time.Now().UTC().Format("20060102-150405")
	name := first + "-2"
	fork := first + "-fork"
	repo, forkRepo := ws+"/"+name, ws+"/"+fork
	t.Cleanup(func() {
		for _, r := range []string{forkRepo, ws + "/" + first, repo} {
			admin.bb(t, "repo", "delete", r, "--yes")
		}
	})

	// Later steps use what earlier ones made, so a failure ends its part.
	step := func(t *testing.T, name string, f func(t *testing.T)) {
		t.Helper()
		if !t.Run(name, f) {
			t.FailNow()
		}
	}

	step(t, "log in and switch", e.login)
	ed := e.useEditor(t)

	e.dir = filepath.Join(e.dir, first)
	if err := os.Mkdir(e.dir, 0o755); err != nil {
		t.Fatal(err)
	}
	e.git(t, "init", "-b", "main")
	writeFile(t, filepath.Join(e.dir, "bitbucket-pipelines.yml"), `pipelines:
  custom:
    ask:
      - variables:
          - name: GREETING
            default: hello
      - step:
          script:
            - echo "greeting=$GREETING"
            - sleep 20
`)
	writeFile(t, filepath.Join(e.dir, "old.txt"), "a\nb\nc\n")
	e.git(t, "add", ".")
	e.git(t, "commit", "-m", "Add pipeline")

	step(t, "repo create, cancelled", func(t *testing.T) {
		r := e.term(t, "repo", "create")
		r.choose("What would you like to do?", "Create a new repository on Bitbucket from scratch", "Create a new repository on Bitbucket from scratch")
		r.input("Repository name", "", ws+"/"+first)
		r.input("Description", "", "bb live test")
		r.choose("Visibility", "Private", "Private")
		projects := r.menu("Project", "")
		if len(projects) == 0 || !regexp.MustCompile(`^\S+ - .+`).MatchString(projects[0]) {
			t.Errorf("projects offered = %q", projects)
		}
		r.send(keyEnter)
		r.confirm(fmt.Sprintf("This will create %q as a private repository on Bitbucket. Continue?", ws+"/"+first), true, false)
		r.exit(2)
		if res := e.bb(t, "repo", "view", ws+"/"+first, "--json", "name"); res.code == 0 {
			t.Errorf("the repository was created anyway: %s", res)
		}
	})

	step(t, "repo create from a local repository", func(t *testing.T) {
		r := e.term(t, "repo", "create")
		r.choose("What would you like to do?", "Create a new repository on Bitbucket from scratch", "Push an existing local repository to Bitbucket")
		r.input("Path to local repository", ".", "")
		r.input("Repository name", first, ws+"/"+first)
		r.input("Description", "", "bb live test")
		r.choose("Visibility", "Private", "Private")
		r.menu("Project", "")
		r.send(keyEnter)
		r.input("What should the new remote be called?", "origin", "")
		r.confirm(`Would you like to push commits from the current branch to "origin"?`, true, true)
		r.confirm(fmt.Sprintf("This will create %q as a private repository on Bitbucket. Continue?", ws+"/"+first), true, true)
		r.expect("Created repository " + ws + "/" + first)
		r.expect("Added remote")
		r.expect("HEAD -> main")
		r.exit(0)
		e.git(t, "fetch", "origin")
		wantEqual(t, "pushed commit", e.git(t, "rev-parse", "origin/main"), e.git(t, "rev-parse", "HEAD"))
	})

	step(t, "repo edit", func(t *testing.T) {
		r := e.term(t, "repo", "edit")
		r.pick("What do you want to edit?", "Description", "Visibility")
		r.input("Description of the repository", "bb live test", "bb live test, edited")
		r.choose("Visibility", "private", "public")
		r.confirm("Change "+ws+"/"+first+"'s visibility to public?", false, false)
		r.expect("Edited repository")
		r.exit(0)
		wantEqual(t, "repository", e.ok(t, "repo", "view", "--json", "description,isPrivate", "--jq", `"\(.description) \(.isPrivate)"`), "bb live test, edited true")

		r = e.term(t, "repo", "edit")
		r.pick("What do you want to edit?", "Visibility")
		r.choose("Visibility", "private", "public")
		r.confirm("Change "+ws+"/"+first+"'s visibility to public?", false, false)
		r.expect("No changes made.")
		r.exit(0)
	})

	step(t, "repo rename", func(t *testing.T) {
		r := e.term(t, "repo", "rename")
		r.input("Rename "+ws+"/"+first+" to:", "", name)
		r.expect("Renamed repository " + repo)
		r.expect(`Updated the "origin" remote`)
		r.exit(0)
		if got := e.git(t, "remote", "get-url", "origin"); !strings.Contains(got, repo) {
			t.Errorf("origin = %s", got)
		}
	})

	t.Run("pull requests", func(t *testing.T) { promptPullRequests(t, e, ed, step) })
	t.Run("variables", func(t *testing.T) { promptVariables(t, e) })
	t.Run("pipelines", func(t *testing.T) { promptPipelines(t, e, repo, step) })
	t.Run("schedules", func(t *testing.T) { promptSchedules(t, e) })
	t.Run("forks", func(t *testing.T) { promptForks(t, e, repo, forkRepo, step) })
	t.Run("rulesets", func(t *testing.T) { promptRulesets(t, e, repo) })
	t.Run("ssh key delete", func(t *testing.T) { promptSSHKey(t, admin, e) })

	t.Run("auth logout, cancelled", func(t *testing.T) {
		r := e.term(t, "auth", "logout")
		if options := r.menu("What account do you want to log out of?", ""); len(options) != 3 {
			t.Errorf("accounts offered = %q", options)
		}
		r.send(keyCtrlC)
		r.exit(2)
		e.ok(t, "auth", "token", "--user", e.email)
	})

	t.Run("repo delete", func(t *testing.T) {
		r := e.term(t, "repo", "delete", repo)
		r.input("Type "+repo+" to confirm deletion:", "", "nope")
		r.expect("confirmation did not match repository name")
		r.exit(1)
		e.ok(t, "repo", "view", repo, "--json", "name")

		r = e.term(t, "repo", "delete", repo)
		r.input("Type "+repo+" to confirm deletion:", "", repo)
		r.expect("Deleted repository " + repo)
		r.exit(0)
		if res := e.bb(t, "repo", "view", repo, "--json", "name"); res.code == 0 {
			t.Errorf("the repository is still there: %s", res)
		}
	})
}

type stepFunc func(t *testing.T, name string, f func(t *testing.T))

func promptPullRequests(t *testing.T, e *env, ed editor, step stepFunc) {
	e.git(t, "switch", "-c", "prompts-one")
	writeFile(t, filepath.Join(e.dir, "one.txt"), "one\n")
	writeFile(t, filepath.Join(e.dir, "é & 100%.txt"), "1\n2\n3\n")
	e.git(t, "rm", "old.txt")
	e.git(t, "add", ".")
	e.git(t, "commit", "-m", "Add one")
	view := func(t *testing.T, jq string) string {
		t.Helper()
		return e.ok(t, "pr", "view", "--json", "title,body,state,reviews,participants", "--jq", jq)
	}
	comments := func(t *testing.T) string {
		t.Helper()
		return strings.TrimSpace(e.ok(t, "api", "repositories/{workspace}/{repo}/pullrequests/1/comments", "--jq", `[.values[] | select(.deleted | not) | .content.raw] | join("|")`))
	}

	step(t, "create, cancelled", func(t *testing.T) {
		r := e.term(t, "pr", "create")
		r.input("Title", "Add one", "")
		r.choose("Body", "Open an editor", "Skip")
		r.choose("What's next?", "Submit", "Cancel")
		r.exit(2)
		wantEqual(t, "pushed branch", e.git(t, "ls-remote", "origin", "prompts-one"), "")
	})
	step(t, "create with the editor", func(t *testing.T) {
		ed.write(t, "line one\n\nline two\n")
		r := e.term(t, "pr", "create")
		r.input("Title", "Add one", "")
		r.choose("Body", "Open an editor", "Open an editor")
		r.choose("What's next?", "Submit", "Submit")
		r.expect("/pull-requests/1")
		r.exit(0)
		ed.opened(t, "")
		wantEqual(t, "pull request", view(t, `"\(.title)|\(.body)"`), "Add one|line one\n\nline two")
	})
	step(t, "edit", func(t *testing.T) {
		ed.write(t, "new body\n")
		r := e.term(t, "pr", "edit")
		r.pick("What would you like to edit?", "Title", "Body")
		r.input("Title", "Add one", "Add one, edited")
		r.exit(0)
		ed.opened(t, "line one\n\nline two")
		wantEqual(t, "pull request", view(t, `"\(.title)|\(.body)"`), "Add one, edited|new body")
	})
	step(t, "comment, then delete it", func(t *testing.T) {
		ed.write(t, "a comment\n")
		e.term(t, "pr", "comment").exit(0)
		ed.opened(t, "")
		wantEqual(t, "comments", comments(t), "a comment")

		r := e.term(t, "pr", "comment", "--delete-last")
		r.confirm(`Delete the comment: "a comment"?`, false, false)
		r.exit(2)
		wantEqual(t, "comments after No", comments(t), "a comment")

		r = e.term(t, "pr", "comment", "--delete-last")
		r.confirm(`Delete the comment: "a comment"?`, false, true)
		r.expect("Comment deleted")
		r.exit(0)
		wantEqual(t, "comments after Yes", comments(t), "")
	})
	step(t, "comment on files and lines", func(t *testing.T) {
		ed.write(t, "from the editor\n")
		e.term(t, "pr", "comment", "--file", "one.txt", "--line", "1").exit(0)
		e.ok(t, "pr", "comment", "--file", "é & 100%.txt", "--line", "2:3", "-b", "a range")
		e.ok(t, "pr", "comment", "--file", "old.txt", "--old-line", "3", "-b", "removed")
		e.ok(t, "pr", "comment", "--file", "one.txt", "-b", "the file")
		out := e.ok(t, "pr", "view", "--comments")
		for _, want := range []string{
			"path:\tone.txt:1\n--\nfrom the editor\n", "path:\té & 100%.txt:2-3\n--\na range\n",
			"path:\told.txt:3 (removed)\n--\nremoved\n", "path:\tone.txt\n--\nthe file\n",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("pr view --comments doesn't show %q:\n%s", want, out)
			}
		}
		for _, tt := range []struct{ file, flag, line, want string }{
			{"one.txt", "--line", "2", "past the end of one.txt, which has 1 line"},
			{"old.txt", "--line", "1", "old.txt was removed"},
			{"one.txt", "--old-line", "1", "one.txt is a new file"},
			{"bitbucket-pipelines.yml", "--line", "1", "isn't changed by pull request"},
		} {
			if r := e.bb(t, "pr", "comment", "--file", tt.file, tt.flag, tt.line, "-b", "x"); r.code != 1 || !strings.Contains(r.stderr, tt.want) {
				t.Errorf("%s %s %s: %s", tt.file, tt.flag, tt.line, r)
			}
		}
	})
	step(t, "tasks", func(t *testing.T) {
		r := e.term(t, "pr", "task", "create")
		r.input("Task", "", "Add a test")
		r.expect("Added task")
		r.exit(0)
		e.ok(t, "pr", "task", "create", "1", "--body", "Update the docs")
		tasks := func() string {
			return strings.TrimSpace(e.ok(t, "pr", "task", "list", "1", "--json", "body,state", "--jq", `[.[] | "\(.body) \(.state)"] | join(", ")`))
		}
		wantEqual(t, "tasks", tasks(), "Add a test UNRESOLVED, Update the docs UNRESOLVED")

		r = e.term(t, "pr", "task", "resolve")
		r.search("Select a task", "Update the docs")
		r.expect("Resolved task")
		r.exit(0)
		wantEqual(t, "tasks", tasks(), "Add a test UNRESOLVED, Update the docs RESOLVED")
		e.term(t, "pr", "task", "list").expect("1 of 2 tasks resolved")
		id := strings.TrimSpace(e.ok(t, "pr", "task", "list", "--state", "resolved", "--json", "id", "--jq", ".[].id"))
		e.ok(t, "pr", "task", "reopen", id)
		wantEqual(t, "tasks", tasks(), "Add a test UNRESOLVED, Update the docs UNRESOLVED")

		r = e.term(t, "pr", "task", "delete", "1", id)
		r.confirm(`Delete the task: "Update the docs"?`, false, false)
		r.exit(2)
		r = e.term(t, "pr", "task", "delete", "1", id)
		r.confirm(`Delete the task: "Update the docs"?`, false, true)
		r.expect("Deleted task")
		r.exit(0)
		wantEqual(t, "tasks", tasks(), "Add a test UNRESOLVED")
	})
	step(t, "review", func(t *testing.T) {
		r := e.term(t, "pr", "review")
		r.choose("What kind of review do you want to give?", "Comment", "Request changes")
		r.choose("Review body", "Open an editor", "Skip")
		r.expect("body cannot be blank for request changes review")
		r.exit(1)

		r = e.term(t, "pr", "review")
		r.choose("What kind of review do you want to give?", "Comment", "Approve")
		r.choose("Review body", "Open an editor", "Skip")
		r.expect("Approved pull request")
		r.exit(0)
		r = e.term(t, "pr", "review", "--undo")
		r.expect("Removed your approval")
		r.exit(0)
	})
	step(t, "merge", func(t *testing.T) {
		branch := strings.Fields(e.ok(t, "api", "repositories/{workspace}/{repo}/refs/branches/main", "--jq", `(.merge_strategies | length), .default_merge_strategy`))
		ed.write(t, "Merged by the prompt test\n")
		r := e.term(t, "pr", "merge")
		methods := r.menu("What merge method would you like to use?", map[string]string{
			"merge_commit": "Create a merge commit", "squash": "Squash and merge", "fast_forward": "Fast-forward",
		}[branch[1]])
		if fmt.Sprint(len(methods)) != branch[0] {
			t.Errorf("merge methods offered = %q, but the branch allows %s", methods, branch[0])
		}
		r.send(keyEnter)
		r.confirm("Delete the branch on Bitbucket?", false, true)
		r.choose("What's next?", "Submit", "Edit commit message")
		r.choose("What's next?", "Submit", "Submit")
		r.expect("Add one, edited")
		r.expect("Deleted branch prompts-one")
		r.exit(0)
		ed.opened(t, "")
		e.git(t, "fetch", "--prune", "origin")
		if got := e.git(t, "log", "-1", "--format=%B", "origin/main"); !strings.Contains(got, "Merged by the prompt test") {
			t.Errorf("merge commit message = %q", got)
		}
		wantEqual(t, "branches left", e.git(t, "branch", "--all", "--list", "*prompts-one"), "")
	})
}

func promptVariables(t *testing.T, e *env) {
	r := e.term(t, "secret", "set", "BB_LIVE_SECRET")
	r.password("Paste your secret:", "made-up-value")
	r.exit(0)
	r = e.term(t, "variable", "set", "BB_LIVE_VAR")
	r.input("Paste your variable:", "", "typed value")
	r.exit(0)
	eventually(t, "the secret is listed", func() bool { return strings.Contains(e.bb(t, "secret", "list").stdout, "BB_LIVE_SECRET") })
	eventually(t, "the variable has its value", func() bool {
		return strings.TrimSpace(e.bb(t, "variable", "get", "BB_LIVE_VAR").stdout) == "typed value"
	})
}

func promptPipelines(t *testing.T, e *env, repo string, step stepFunc) {
	e.git(t, "switch", "main")
	e.ok(t, "repo", "sync")
	if r := e.bb(t, "api", "-X", "PUT", "repositories/"+repo+"/pipelines_config", "-F", "enabled=true", "--silent"); r.code != 0 {
		t.Skipf("can't enable pipelines in this workspace: %s", r.stderr)
	}
	r := e.term(t, "workflow", "run", "ask")
	r.input("GREETING", "hello", "typed")
	if r.expectAny("Started custom pipeline ask on main (#1)", "HTTP 4") == 1 {
		r.exit(1)
		t.Skipf("this workspace can't run pipelines:\n%s", r.text())
	}
	r.exit(0)
	listed := func(t *testing.T, number string) {
		t.Helper()
		eventually(t, "run #"+number+" is listed", func() bool {
			return slices.Contains(strings.Fields(e.bb(t, "run", "list", "--json", "number", "--jq", ".[].number").stdout), number)
		})
	}
	step(t, "watch", func(t *testing.T) {
		listed(t, "1")
		r := e.term(t, "run", "watch")
		r.search("Select a run", "#1")
		r.expect("Refreshing run status every 3 seconds")
		out := r.exit(0)
		if !strings.Contains(out, "completed with 'success'") {
			t.Skipf("the run didn't succeed, so the rest can't be checked:\n%s", out)
		}
	})
	step(t, "view the log", func(t *testing.T) {
		r := e.term(t, "run", "view", "--log")
		r.search("Select a run", "#1")
		r.expect("greeting=typed")
		r.exit(0)
	})
	step(t, "rerun and cancel", func(t *testing.T) {
		r := e.term(t, "run", "rerun")
		r.search("Select a run", "#1")
		r.expect("Requested rerun of run #1 as #2")
		r.exit(0)
		listed(t, "2")
		r = e.term(t, "run", "cancel")
		r.search("Select a run", "#2")
		r.expect("Request to cancel run #2 submitted")
		r.exit(0)
	})
}

func promptSchedules(t *testing.T, e *env) {
	r := e.term(t, "schedule", "create", "ask", "--cron", "7 3 1 1 *", "--disabled")
	r.expect("using the defaults of GREETING")
	r.expect("for custom: ask on main: 7 3 1 1 * (UTC)")
	r.exit(0)
	eventually(t, "the schedule is listed", func() bool { return strings.Contains(e.ok(t, "schedule", "list"), "custom: ask") })

	const label, question = "custom: ask on main: 7 3 1 1 * [disabled]", "Delete the schedule for custom: ask on main (7 3 1 1 *)?"
	r = e.term(t, "schedule", "delete")
	r.search("Select a schedule", label)
	r.confirm(question, false, false)
	r.exit(2)
	r = e.term(t, "schedule", "delete")
	r.search("Select a schedule", label)
	r.confirm(question, false, true)
	r.expect("Deleted schedule")
	r.exit(0)
}

func promptRulesets(t *testing.T, e *env, repo string) {
	for _, restriction := range []string{
		`{"kind":"delete","branch_match_kind":"glob","pattern":"keep*now"}`,
		`{"kind":"push","branch_match_kind":"glob","pattern":"keep*now","users":[],"groups":[]}`,
		`{"kind":"require_approvals_to_merge","value":2,"branch_match_kind":"glob","pattern":"keep*now"}`,
		`{"kind":"force","branch_match_kind":"branching_model","branch_type":"feature","pattern":""}`,
	} {
		body := filepath.Join(t.TempDir(), "restriction.json")
		writeFile(t, body, restriction)
		e.ok(t, "api", "-X", "POST", "repositories/"+repo+"/branch-restrictions", "--input", body, "--silent")
	}
	wantEqual(t, "ruleset list", e.ok(t, "ruleset", "list", "-R", repo), "keep*now\t3\ntype: feature\t1")
	r := e.term(t, "ruleset", "view", "-R", repo)
	r.choose("Which ruleset would you like to view?", "keep*now", "keep*now")
	r.expect("- Nobody can push\n- The branch can't be deleted\n- Merge check: at least 2 approvals\n")
	r.expect("Merge checks only warn here")
	r.exit(0)
	for branch, want := range map[string]string{
		"keep/this/now": "3 rules apply", "feature/x": "1 rule applies", "other": "0 rules apply",
	} {
		if out := e.ok(t, "ruleset", "check", branch, "-R", repo); !strings.HasPrefix(out, want+" to branch "+branch) {
			t.Errorf("ruleset check %s:\n%s", branch, out)
		}
	}
}

func promptForks(t *testing.T, e *env, repo, forkRepo string, step stepFunc) {
	ws, fork, _ := strings.Cut(forkRepo, "/")
	const whichBase = "Which should be the base repository (used for e.g. querying pull requests) for this directory?"

	step(t, "repo fork", func(t *testing.T) {
		r := e.term(t, "repo", "fork", "--workspace", ws, "--fork-name", fork)
		r.confirm("Would you like to add a remote for the fork?", true, true)
		r.expect("Renamed remote origin to upstream")
		r.expect("Added remote origin")
		r.exit(0)
		for remote, want := range map[string]string{"origin": forkRepo, "upstream": repo} {
			if got := e.git(t, "remote", "get-url", remote); !strings.Contains(got, want) {
				t.Errorf("%s = %s, want %s", remote, got, want)
			}
		}
	})
	step(t, "repo set-default", func(t *testing.T) {
		r := e.term(t, "repo", "set-default")
		r.choose("Which repository should be the default?", "", forkRepo)
		r.exit(0)
		wantEqual(t, "default repository", e.ok(t, "repo", "set-default", "--view"), forkRepo)
	})
	step(t, "the base repository is asked for once", func(t *testing.T) {
		e.ok(t, "repo", "set-default", "--unset")
		r := e.term(t, "pr", "list")
		r.choose(whichBase, "", repo)
		r.exit(0)
		if out := e.term(t, "pr", "list").exit(0); strings.Contains(out, whichBase) {
			t.Errorf("asked again:\n%s", out)
		}
	})
	step(t, "pr create asks where to push", func(t *testing.T) {
		eventually(t, "the fork is ready", func() bool { return e.bb(t, "repo", "view", forkRepo, "--json", "name").code == 0 })
		e.git(t, "switch", "-c", "prompts-two")
		e.git(t, "commit", "--allow-empty", "-m", "Add two")
		r := e.term(t, "pr", "create")
		r.choose("Where should we push the 'prompts-two' branch?", repo, forkRepo)
		r.input("Title", "Add two", "")
		r.choose("Body", "Open an editor", "Skip")
		r.choose("What's next?", "Submit", "Submit as draft")
		r.expect(repo + "/pull-requests/2")
		r.exit(0)
		wantEqual(t, "pull request", e.ok(t, "api", "repositories/"+repo+"/pullrequests/2",
			"--jq", `"\(.source.repository.full_name) \(.destination.repository.full_name) \(.draft)"`), forkRepo+" "+repo+" true")
	})
	step(t, "delete the fork", func(t *testing.T) {
		r := e.term(t, "repo", "delete", forkRepo)
		r.input("Type "+forkRepo+" to confirm deletion:", "", forkRepo)
		r.expect("Deleted repository " + forkRepo)
		r.exit(0)
	})
}

func promptSSHKey(t *testing.T, admin, e *env) {
	title := "bb-live-prompts-" + time.Now().UTC().Format("20060102-150405")
	keyFile := filepath.Join(t.TempDir(), "id")
	if out, err := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", title, "-f", keyFile).CombinedOutput(); err != nil {
		t.Skipf("ssh-keygen: %v: %s", err, out)
	}
	// Keys belong to an account, not a workspace, so bb uses the active one.
	e.ok(t, "auth", "switch", "--user", e.email)
	e.ok(t, "ssh-key", "add", keyFile+".pub", "--title", title)
	id := ""
	for _, line := range strings.Split(e.ok(t, "ssh-key", "list"), "\n") {
		if f := strings.Split(line, "\t"); len(f) > 1 && f[0] == title {
			id = f[1]
		}
	}
	if id == "" {
		t.Fatal("added SSH key not listed")
	}
	t.Cleanup(func() { admin.bb(t, "ssh-key", "delete", id, "--yes") })

	r := e.term(t, "ssh-key", "delete", id)
	r.input("Type "+title+" to confirm deletion:", "", "nope")
	r.expect("confirmation did not match key title")
	r.exit(1)
	if !strings.Contains(e.ok(t, "ssh-key", "list"), title) {
		t.Error("the key was deleted anyway")
	}
	r = e.term(t, "ssh-key", "delete", id)
	r.input("Type "+title+" to confirm deletion:", "", title)
	r.expect("deleted from your account")
	r.exit(0)
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestPaid covers Downloads and snippets, which need a paid plan. It adds one
// file to BB_LIVE_PAID_REPO's Downloads and one private snippet to its
// workspace at a time, and deletes them.
func TestPaid(t *testing.T) {
	repo, user := os.Getenv("BB_LIVE_PAID_REPO"), os.Getenv("BB_LIVE_PAID_USER")
	if repo == "" || user == "" {
		t.Skip("set BB_LIVE_PAID_REPO and BB_LIVE_PAID_USER to test Downloads and snippets on a paid plan")
	}
	admin, e := setupAs(t, repo, user), setupAs(t, repo, user)
	ws := strings.Split(repo, "/")[0]
	stamp := time.Now().UTC().Format("20060102-150405")
	admin.vars = append(admin.vars, "BB_REPO="+repo)
	t.Run("downloads", func(t *testing.T) { downloadSteps(t, admin, stamp) })
	t.Run("snippets", func(t *testing.T) { snippetSteps(t, admin, stamp) })

	if !t.Run("log in and switch", e.login) {
		t.FailNow()
	}
	ed := e.useEditor(t)
	name := "bb-live-prompts-" + stamp + ".txt"
	file := filepath.Join(e.dir, name)
	writeFile(t, file, "first\n")

	t.Run("download prompts", func(t *testing.T) {
		t.Cleanup(func() { admin.bb(t, "downloads", "delete", name, "--yes") })
		e.ok(t, "downloads", "upload", file, "-R", repo)
		r := e.term(t, "downloads", "get", "-D", "got", "-R", repo)
		r.pick("Select downloads", name)
		r.exit(0)
		got, err := os.ReadFile(filepath.Join(e.dir, "got", name))
		if err != nil || string(got) != "first\n" {
			t.Errorf("downloaded %q, %v", got, err)
		}
		question := "Delete " + name + " from " + repo + "?"
		r = e.term(t, "downloads", "delete", name, "-R", repo)
		r.confirm(question, false, false)
		r.exit(2)
		r = e.term(t, "downloads", "delete", name, "-R", repo)
		r.confirm(question, false, true)
		r.expect("Deleted " + name)
		r.exit(0)
	})

	t.Run("snippet prompts", func(t *testing.T) {
		title := "bb-live-prompts-" + stamp
		url := strings.TrimSpace(e.ok(t, "gist", "create", file, "--desc", title, "--workspace", ws))
		t.Cleanup(func() { admin.bb(t, "gist", "delete", url, "--yes") })
		e.vars = append(e.vars, "BB_WORKSPACE="+ws)
		r := e.term(t, "gist", "view")
		r.search("Select a gist", title)
		r.expect("first")
		r.exit(0)

		ed.write(t, "second\n")
		e.term(t, "gist", "edit", url).exit(0)
		ed.opened(t, "first")
		wantEqual(t, "snippet", e.ok(t, "gist", "view", url, "--raw", "--filename", name), "second")

		question := fmt.Sprintf("Delete %q gist?", title)
		r = e.term(t, "gist", "delete", url)
		r.confirm(question, false, false)
		r.exit(2)
		r = e.term(t, "gist", "delete", url)
		r.confirm(question, false, true)
		r.expect("deleted")
		r.exit(0)
	})
}
