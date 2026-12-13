package ruleset_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

const (
	projectNote = "Rules inherited from the project aren't included, as Bitbucket's API leaves them out.\n"
	settingsURL = "https://bitbucket.org/acme/widgets/admin/branch-restrictions"
)

const restrictions = `{"values":[
	{"id":9,"kind":"delete","branch_match_kind":"branching_model","branch_type":"feature","pattern":""},
	{"id":8,"kind":"force","branch_match_kind":"branching_model","branch_type":"production","pattern":""},
	{"id":7,"kind":"require_approvals_to_merge","branch_match_kind":"glob","pattern":"release/*","value":1},
	{"id":6,"kind":"enforce_merge_checks","branch_match_kind":"glob","pattern":"release/*"},
	{"id":5,"kind":"something_new","branch_match_kind":"glob","pattern":"main","value":3},
	{"id":4,"kind":"require_approvals_to_merge","branch_match_kind":"glob","pattern":"main","value":2},
	{"id":3,"kind":"delete","branch_match_kind":"glob","pattern":"main"},
	{"id":2,"kind":"restrict_merges","branch_match_kind":"glob","pattern":"main","users":[],"groups":[]},
	{"id":1,"kind":"push","branch_match_kind":"glob","pattern":"main",
	 "users":[{"nickname":"monalisa"},{"nickname":"octocat"}],"groups":[{"name":"Admins","slug":"admins"}]}
]}`

func setup(t *testing.T) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	return e
}

func withRestrictions(t *testing.T, body string) *cmdtest.Env {
	e := setup(t)
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/branch-restrictions"), httpmock.StringResponse(body))
	return e
}

func stubModel(e *cmdtest.Env) {
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/effective-branching-model"), httpmock.StringResponse(
		`{"development":{"name":"develop"},"production":{"name":"main"},"branch_types":[{"kind":"feature","prefix":"feature/"},{"kind":"hotfix","prefix":"hotfix/"}]}`))
}

func run(e *cmdtest.Env, args ...string) error {
	return cmdtest.RunArgs(root.NewCmdRoot(e.Factory), append(append([]string{"ruleset"}, args...), "-R", "acme/widgets")...)
}

func TestList(t *testing.T) {
	for _, tt := range []struct {
		name string
		args []string
		tty  bool
		want string
	}{
		{"piped", nil, false, "main\t5\nrelease/*\t2\ntype: feature\t1\ntype: production\t1\n"},
		{"terminal", nil, true, "\nShowing 4 rulesets in acme/widgets\n\nNAME              RULES\nmain              5\nrelease/*         2\ntype: feature     1\ntype: production  1\n"},
		{"json", []string{"--json", "branchType,name,pattern,rules", "--jq", ".[2] | tojson"}, false,
			`{"branchType":"feature","name":"type: feature","pattern":"","rules":[{"description":"The branch can't be deleted","groups":[],"id":9,"type":"delete","users":[],"value":null}]}` + "\n"},
		{"json people", []string{"--json", "rules", "--jq", ".[0].rules[0] | [.type, .users, .groups] | tojson"}, false, `["push",["monalisa","octocat"],["admins"]]` + "\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			e := withRestrictions(t, restrictions)
			if tt.tty {
				e.TTY()
			}
			if err := run(e, append([]string{"list"}, tt.args...)...); err != nil {
				t.Fatal(err)
			}
			if got := e.Stdout.String(); got != tt.want {
				t.Errorf("stdout:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}

func TestListNone(t *testing.T) {
	var none cmdutil.NoResultsError
	err := run(withRestrictions(t, `{"values":[]}`), "list")
	if !errors.As(err, &none) || err.Error()+"\n" != "no rulesets found in acme/widgets\n"+projectNote {
		t.Errorf("err = %v", err)
	}
}

const mainRules = `- Only monalisa, octocat and the Admins group can push
- Nobody can merge pull requests
- The branch can't be deleted
- Merge check: at least 2 approvals
- something_new: 3

! Merge checks only warn here: people can still merge without meeting them
`

func TestView(t *testing.T) {
	t.Run("by name", func(t *testing.T) {
		e := withRestrictions(t, restrictions)
		if err := run(e, "view", "main"); err != nil {
			t.Fatal(err)
		}
		if got, want := e.Stdout.String(), "main\n\n"+mainRules; got != want {
			t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
		}
	})
	t.Run("enforced checks, picked", func(t *testing.T) {
		e := withRestrictions(t, restrictions).TTY()
		e.Prompter.RegisterSelect("Which ruleset would you like to view?", []string{"main", "release/*", "type: feature", "type: production"},
			func(_, _ string, _ []string) (int, error) { return 1, nil })
		if err := run(e, "view"); err != nil {
			t.Fatal(err)
		}
		want := "release/*\n\n- Merge check: at least 1 approval\n- Merge checks must pass before merging\n"
		if got := e.Stdout.String(); got != want {
			t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
		}
	})
	for _, tt := range []struct {
		name string
		args []string
		e    *cmdtest.Env
		want string
	}{
		{"unknown", []string{"view", "nope"}, withRestrictions(t, restrictions), `no ruleset named "nope" in acme/widgets; rulesets: main, release/*, type: feature, type: production`},
		{"none", []string{"view", "main"}, withRestrictions(t, `{"values":[]}`), "no rulesets found in acme/widgets"},
		{"no name", []string{"view"}, setup(t), "a ruleset name must be provided when not running interactively"},
		{"two branches", []string{"check", "main", "--default"}, setup(t), "specify only one of `--default` or a branch name"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := run(tt.e, tt.args...); err == nil || err.Error() != tt.want {
				t.Errorf("err = %v, want %s", err, tt.want)
			}
		})
	}
}

func TestCheck(t *testing.T) {
	for branch, want := range map[string]string{
		"main": "6 rules apply to branch main in repo acme/widgets\n\n" +
			"- Only monalisa, octocat and the Admins group can push\n  (configured in ruleset main)\n" +
			"- Nobody can merge pull requests\n  (configured in ruleset main)\n" +
			"- The branch can't be deleted\n  (configured in ruleset main)\n" +
			"- Merge check: at least 2 approvals\n  (configured in ruleset main)\n" +
			"- something_new: 3\n  (configured in ruleset main)\n" +
			"- History can't be rewritten (no force pushes)\n  (configured in ruleset type: production)\n" +
			"\n! Merge checks only warn here: people can still merge without meeting them\n",
		"feature/a/b": "1 rule applies to branch feature/a/b in repo acme/widgets\n\n" +
			"- The branch can't be deleted\n  (configured in ruleset type: feature)\n",
		"release/1.2": "2 rules apply to branch release/1.2 in repo acme/widgets\n\n" +
			"- Merge check: at least 1 approval\n  (configured in ruleset release/*)\n" +
			"- Merge checks must pass before merging\n  (configured in ruleset release/*)\n",
		"develop": "0 rules apply to branch develop in repo acme/widgets\n\n",
	} {
		t.Run(branch, func(t *testing.T) {
			e := withRestrictions(t, restrictions)
			stubModel(e)
			if err := run(e, "check", branch); err != nil {
				t.Fatal(err)
			}
			if got := e.Stdout.String(); got != want {
				t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
			}
			if got := e.Stderr.String(); got != "" {
				t.Errorf("stderr = %q", got)
			}
		})
	}
}

func TestCheckWhichBranch(t *testing.T) {
	// Without rules for branch types, the branching model isn't fetched.
	const onlyMain = `{"values":[{"id":3,"kind":"delete","branch_match_kind":"glob","pattern":"main"}]}`
	t.Run("--default", func(t *testing.T) {
		e := withRestrictions(t, onlyMain).TTY()
		e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets"), httpmock.StringResponse(`{"mainbranch":{"name":"main"}}`))
		if err := run(e, "check", "--default"); err != nil {
			t.Fatal(err)
		}
		if got := e.Stdout.String(); !strings.HasPrefix(got, "1 rule applies to branch main in repo acme/widgets\n") {
			t.Errorf("stdout:\n%s", got)
		}
		if got := e.Stderr.String(); got != "\n"+projectNote {
			t.Errorf("stderr = %q", got)
		}
	})
	t.Run("current", func(t *testing.T) {
		e := withRestrictions(t, onlyMain)
		e.GitRepo(t, "origin git@bitbucket.org:acme/widgets.git")
		if err := run(e, "check"); err != nil {
			t.Fatal(err)
		}
		if got := e.Stdout.String(); !strings.Contains(got, " to branch ma") { // main or master, as git is set up
			t.Errorf("stdout:\n%s", got)
		}
	})
}

func TestWeb(t *testing.T) {
	for _, sub := range []string{"list", "view", "check"} {
		e := setup(t)
		if err := run(e, sub, "--web"); err != nil {
			t.Fatal(err)
		}
		if len(e.Browser.URLs) != 1 || e.Browser.URLs[0] != settingsURL {
			t.Errorf("%s opened %v", sub, e.Browser.URLs)
		}
	}
}
