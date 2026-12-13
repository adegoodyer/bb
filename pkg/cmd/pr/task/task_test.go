package task_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/pr/prtest"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

const path = "repositories/acme/widgets/pullrequests/12/tasks"

const tasksJSON = `{"values":[
	{"id":101,"state":"RESOLVED","content":{"raw":"Add a test"},"creator":{"nickname":"monalisa"},"created_on":"2026-12-01T10:00:00.5+00:00",
	 "resolved_on":"2026-12-02T10:00:00.5+00:00","resolved_by":{"nickname":"hubot"},"links":{"html":{"href":"https://bitbucket.org/acme/widgets/pull-requests/12/_/diff#task-101"}}},
	{"id":102,"state":"UNRESOLVED","content":{"raw":"Update\nthe docs"},"creator":{"nickname":"octocat"},"created_on":"2026-12-01T11:00:00+00:00","resolved_on":null,"resolved_by":null},
	{"id":103,"state":"UNRESOLVED","content":{"raw":"Tell the team"},"creator":{"nickname":"octocat"},"created_on":"2026-12-01T12:00:00+00:00"}
]}`

func run(e *cmdtest.Env, args ...string) error {
	return cmdtest.RunArgs(root.NewCmdRoot(e.Factory), append(append([]string{"pr", "task"}, args...), "-R", "acme/widgets")...)
}

func setup(t *testing.T) *cmdtest.Env {
	e := prtest.Setup(t)
	e.HTTP.Register(httpmock.QueryMatcher("GET", path, map[string]string{"pagelen": "100"}), httpmock.StringResponse(tasksJSON))
	return e
}

func TestList(t *testing.T) {
	for _, tt := range []struct {
		name string
		args []string
		tty  bool
		want string
	}{
		{"piped", nil, false, "101\tAdd a test\tresolved\tmonalisa\n102\tUpdate the docs\tunresolved\toctocat\n103\tTell the team\tunresolved\toctocat\n"},
		{"unresolved", []string{"-s", "unresolved"}, false, "102\tUpdate the docs\tunresolved\toctocat\n103\tTell the team\tunresolved\toctocat\n"},
		{"terminal", []string{"--state", "resolved"}, true, "\n1 of 3 tasks resolved on pull request acme/widgets#12\n\n" +
			"ID   TASK        STATE     CREATOR\n101  Add a test  resolved  monalisa\n"},
		{"json", []string{"--json", "body,createdAt,id,resolvedAt,state,url", "--jq", ".[0] | tojson"}, false,
			`{"body":"Add a test","createdAt":"2026-12-01T10:00:00Z","id":101,"resolvedAt":"2026-12-02T10:00:00Z","state":"RESOLVED","url":"https://bitbucket.org/acme/widgets/pull-requests/12/_/diff#task-101"}` + "\n"},
		{"json, unresolved", []string{"--json", "resolvedAt,resolvedBy", "--jq", ".[1] | tojson"}, false, `{"resolvedAt":null,"resolvedBy":null}` + "\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			e := setup(t)
			if tt.tty {
				e.TTY()
			}
			if err := run(e, append([]string{"list", "12"}, tt.args...)...); err != nil {
				t.Fatal(err)
			}
			if got := e.Stdout.String(); got != tt.want {
				t.Errorf("stdout:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}

func TestListNone(t *testing.T) {
	for state, want := range map[string]string{"all": "no tasks on pull request acme/widgets#12", "resolved": "no resolved tasks on pull request acme/widgets#12"} {
		e := prtest.Setup(t)
		e.HTTP.Register(httpmock.REST("GET", path), httpmock.StringResponse(`{"values":[]}`))
		var none cmdutil.NoResultsError
		if err := run(e, "list", "12", "-s", state); !errors.As(err, &none) || err.Error() != want {
			t.Errorf("err = %v, want %s", err, want)
		}
	}
}

func TestCreate(t *testing.T) {
	const url = "https://bitbucket.org/acme/widgets/pull-requests/12/_/diff#task-104"
	stub := func(e *cmdtest.Env, body *map[string]any) {
		e.HTTP.Register(httpmock.REST("POST", path), prtest.Capture(body, `{"id":104,"links":{"html":{"href":"`+url+`"}}}`))
	}
	want := map[string]any{"content": map[string]any{"raw": "Add a test"}}
	t.Run("--body", func(t *testing.T) {
		e := prtest.Setup(t)
		var body map[string]any
		stub(e, &body)
		if err := run(e, "create", "12", "-b", "Add a test"); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(body, want) || e.Stdout.String() != url+"\n" || e.Stderr.String() != "" {
			t.Errorf("body = %v, stdout = %q, stderr = %q", body, e.Stdout, e.Stderr)
		}
	})
	t.Run("--body-file", func(t *testing.T) {
		e := prtest.Setup(t)
		e.Stdin.WriteString("Add a test\n")
		var body map[string]any
		stub(e, &body)
		if err := run(e, "create", "12", "-F", "-"); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(body, want) {
			t.Errorf("body = %v", body)
		}
	})
	t.Run("prompt", func(t *testing.T) {
		e := prtest.Setup(t).TTY()
		e.Prompter.RegisterInput("Task", func(string, string) (string, error) { return "Add a test", nil })
		var body map[string]any
		stub(e, &body)
		if err := run(e, "create", "12"); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(body, want) || e.Stderr.String() != "✓ Added task 104 to pull request acme/widgets#12\n" {
			t.Errorf("body = %v, stderr = %q", body, e.Stderr)
		}
	})
	t.Run("blank", func(t *testing.T) {
		if err := run(prtest.Setup(t), "create", "12", "-b", " "); err == nil || err.Error() != "task cannot be blank" {
			t.Errorf("err = %v", err)
		}
	})
}

func TestResolveAndReopen(t *testing.T) {
	for _, tt := range []struct {
		verb, id, state, stderr string
	}{
		{"resolve", "102", "RESOLVED", "✓ Resolved task 102: Update the docs\n"},
		{"reopen", "101", "UNRESOLVED", "✓ Reopened task 101: Add a test\n"},
	} {
		t.Run(tt.verb, func(t *testing.T) {
			e := setup(t).TTY()
			var body map[string]any
			e.HTTP.Register(httpmock.REST("PUT", path+"/"+tt.id), prtest.Capture(&body, `{}`))
			if err := run(e, tt.verb, "12", tt.id); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(body, map[string]any{"state": tt.state}) || e.Stderr.String() != tt.stderr {
				t.Errorf("body = %v, stderr = %q", body, e.Stderr)
			}
		})
	}
}

func TestOnlyTaskIDUsesCurrentBranch(t *testing.T) {
	e := setup(t)
	e.GitRepo(t, "origin git@bitbucket.org:acme/widgets.git")
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pullrequests"), httpmock.StringResponse(`{"values":[{"id":12}]}`))
	e.HTTP.Register(httpmock.REST("PUT", path+"/102"), httpmock.StringResponse(`{}`))
	if err := run(e, "resolve", "102"); err != nil {
		t.Fatal(err)
	}
}

func TestChoose(t *testing.T) {
	for verb, options := range map[string][]string{ // only those the command would change
		"resolve": {"Update the docs (102)", "Tell the team (103)"},
		"reopen":  {"Add a test (101)"},
	} {
		t.Run(verb, func(t *testing.T) {
			e := setup(t).TTY()
			e.Prompter.RegisterSelect("Select a task", options, func(_, _ string, o []string) (int, error) { return len(o) - 1, nil })
			id := map[string]string{"resolve": "103", "reopen": "101"}[verb]
			e.HTTP.Register(httpmock.REST("PUT", path+"/"+id), httpmock.StringResponse(`{}`))
			// A URL alone can only be the pull request.
			if err := run(e, verb, "https://bitbucket.org/acme/widgets/pull-requests/12"); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestDelete(t *testing.T) {
	stubDelete := func(e *cmdtest.Env) {
		e.HTTP.Register(httpmock.REST("DELETE", path+"/102"), httpmock.StatusStringResponse(204, ""))
	}
	t.Run("--yes", func(t *testing.T) {
		e := setup(t)
		stubDelete(e)
		if err := run(e, "delete", "12", "102", "--yes"); err != nil {
			t.Fatal(err)
		}
	})
	for _, answer := range []bool{true, false} {
		e := setup(t).TTY()
		e.Prompter.RegisterConfirm(`Delete the task: "Update the docs"?`, func(_ string, def bool) (bool, error) {
			if def {
				t.Error("the default should be No")
			}
			return answer, nil
		})
		if answer {
			stubDelete(e)
		}
		if err := run(e, "delete", "12", "102"); answer && err != nil || !answer && !errors.Is(err, cmdutil.ErrCancel) {
			t.Errorf("answer %v: err = %v", answer, err)
		}
	}
}

func TestErrors(t *testing.T) {
	login := func(t *testing.T) *cmdtest.Env {
		e := cmdtest.New(t)
		e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
		return e
	}
	for _, tt := range []struct {
		args  []string
		setup func(*testing.T) *cmdtest.Env
		want  string
	}{
		{[]string{"list", "12", "-s", "done"}, login, `invalid argument "done" for "-s, --state" flag: valid values are {unresolved|resolved|all}`},
		{[]string{"create", "12"}, login, "`--body` or `--body-file` required when not running interactively"},
		{[]string{"resolve"}, login, "task ID required when not running interactively"},
		{[]string{"resolve", "12", "abc"}, login, `invalid task ID: "abc"`},
		{[]string{"delete", "12", "102"}, login, "--yes required when not running interactively"},
		{[]string{"resolve", "12", "999"}, setup, "no task with ID 999 on pull request acme/widgets#12"},
	} {
		if err := run(tt.setup(t), tt.args...); err == nil || err.Error() != tt.want {
			t.Errorf("%s: err = %v, want %s", strings.Join(tt.args, " "), err, tt.want)
		}
	}
}

func TestPullRequestNumberAlone(t *testing.T) {
	e := setup(t)
	e.GitRepo(t, "origin git@bitbucket.org:acme/widgets.git")
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pullrequests"), httpmock.StringResponse(`{"values":[{"id":12}]}`))
	want := "no task with ID 13 on pull request acme/widgets#12\nfor another pull request, give its number before the task ID"
	if err := run(e, "resolve", "13"); err == nil || err.Error() != want {
		t.Errorf("err = %v", err)
	}
}
