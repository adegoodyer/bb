package list_test

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmd/run/runtest"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

var created = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

func setup(t *testing.T) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	return e
}

func stubList(e *cmdtest.Env, q map[string]string, body string) {
	e.HTTP.Register(httpmock.QueryMatcher("GET", "repositories/acme/widgets/pipelines/", q), httpmock.StringResponse(body))
}

func run(e *cmdtest.Env, args ...string) error {
	return cmdtest.RunArgs(root.NewCmdRoot(e.Factory), append([]string{"run", "list", "-R", "acme/widgets"}, args...)...)
}

func TestListPiped(t *testing.T) {
	e := setup(t)
	stubList(e, map[string]string{"sort": "-created_on", "pagelen": "20"}, runtest.Page(
		runtest.Run(42, "default:", "main", "PUSH", "COMPLETED/SUCCESSFUL", created, 62),
		runtest.Run(41, "custom:deploy", "main", "MANUAL", "COMPLETED/FAILED", created, 5),
	))
	if err := run(e); err != nil {
		t.Fatal(err)
	}
	want := "completed\tsuccess\tdefault\tmain\tpush\t42\t1m2s\t2026-12-01T10:00:00Z\n" +
		"completed\tfailure\tcustom: deploy\tmain\tmanual\t41\t5s\t2026-12-01T10:00:00Z\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%q\nwant:\n%q", got, want)
	}
}

func TestListTTY(t *testing.T) {
	e := setup(t).TTY()
	ago := time.Now().Add(-49 * time.Hour)
	stubList(e, nil, runtest.Page(
		runtest.Run(42, "default:", "main", "PUSH", "COMPLETED/SUCCESSFUL", ago, 62),
		runtest.Run(41, "custom:deploy", "main", "MANUAL", "COMPLETED/FAILED", ago, 5),
		runtest.Run(40, "branches:main", "main", "PUSH", "COMPLETED/STOPPED", ago, 1),
	))
	if err := run(e); err != nil {
		t.Fatal(err)
	}
	want := "STATUS  PIPELINE        BRANCH  TRIGGER  ID   ELAPSED  AGE\n" +
		"✓       default         main    push     #42  1m2s     about 2 days ago\n" +
		"X       custom: deploy  main    manual   #41  5s       about 2 days ago\n" +
		"-       branches: main  main    push     #40  1s       about 2 days ago\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
	}
}

func TestListFilters(t *testing.T) {
	tests := []struct {
		args []string
		q    map[string]string
	}{
		{[]string{"-b", "main"}, map[string]string{"target.branch": "main"}},
		{[]string{"-s", "success"}, map[string]string{"status": "PASSED"}},
		{[]string{"-s", "failure"}, map[string]string{"status": "FAILED"}},
		{[]string{"-s", "queued"}, map[string]string{"status": "PENDING"}},
		{[]string{"-s", "in_progress"}, map[string]string{"status": "BUILDING"}},
		{[]string{"-s", "cancelled"}, map[string]string{"status": "STOPPED"}},
		{[]string{"-e", "manual"}, map[string]string{"trigger_type": "MANUAL"}},
		{[]string{"-e", "schedule"}, map[string]string{"trigger_type": "SCHEDULED"}},
		{[]string{"-e", "scheduled"}, map[string]string{"trigger_type": "SCHEDULED"}},
		{[]string{"-w", "deploy"}, map[string]string{"target.selector.pattern": "deploy"}},
		{[]string{"-c", "abc123"}, map[string]string{"target.commit.hash": "abc123"}},
		{[]string{"-L", "5"}, map[string]string{"pagelen": "5"}},
	}
	for _, tt := range tests {
		t.Run(tt.args[0]+" "+tt.args[1], func(t *testing.T) {
			e := setup(t)
			stubList(e, tt.q, runtest.Page(runtest.Run(42, "default:", "main", "PUSH", "COMPLETED/SUCCESSFUL", created, 1)))
			if err := run(e, tt.args...); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestListUserAndCompleted(t *testing.T) {
	e := setup(t)
	e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StringResponse(`{"uuid":"{me}"}`))
	stubList(e, map[string]string{"creator.uuid": "{me}"}, runtest.Page(
		runtest.Run(42, "default:", "main", "PUSH", "IN_PROGRESS", created, 0),
		runtest.Run(41, "default:", "main", "PUSH", "COMPLETED/SUCCESSFUL", created, 3),
	))
	if err := run(e, "-u", "@me", "-s", "completed", "--json", "number"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); got != `[{"number":41}]`+"\n" {
		t.Errorf("stdout = %s", got)
	}
}

// page is a response with a link to the next page.
func page(next string, runs ...map[string]any) string {
	return runtest.JSON(map[string]any{"values": runs, "next": "https://api.bitbucket.org/2.0/repositories/acme/widgets/pipelines/?page=" + next})
}

func TestListCreated(t *testing.T) {
	day := func(d int) time.Time { return time.Date(2026, 12, d, 10, 0, 0, 0, time.UTC) }
	one := func(number, d int) map[string]any {
		return runtest.Run(number, "default:", "main", "PUSH", "COMPLETED/SUCCESSFUL", day(d), 1)
	}

	t.Run("reads on until the range, and stops after it", func(t *testing.T) {
		e := setup(t)
		stubList(e, map[string]string{"pagelen": "100", "page": ""}, page("2", one(9, 9), one(8, 8)))
		stubList(e, map[string]string{"page": "2"}, page("3", one(7, 7), one(6, 6), one(5, 5))) // page 3 isn't stubbed
		if err := run(e, "--created", "2026-12-06..2026-12-07", "--json", "number"); err != nil {
			t.Fatal(err)
		}
		if got := e.Stdout.String(); got != `[{"number":7},{"number":6}]`+"\n" {
			t.Errorf("stdout = %s", got)
		}
	})
	t.Run("with other filters and a limit", func(t *testing.T) {
		e := setup(t)
		stubList(e, map[string]string{"target.branch": "main"}, page("2",
			runtest.Run(9, "default:", "main", "PUSH", "IN_PROGRESS", day(9), 0), one(8, 8), one(7, 7)))
		if err := run(e, "--created", ">=2026-12-01", "-b", "main", "-s", "completed", "-L", "1", "--json", "number"); err != nil {
			t.Fatal(err)
		}
		if got := e.Stdout.String(); got != `[{"number":8}]`+"\n" {
			t.Errorf("stdout = %s", got)
		}
	})
	t.Run("invalid", func(t *testing.T) {
		for arg, want := range map[string]string{
			"yesterday": `invalid argument "yesterday" for "--created" flag: "yesterday" isn't a date like 2026-12-01 or 2026-12-01T10:00:00Z`,
			"":          `invalid argument "" for "--created" flag: "" isn't a date like 2026-12-01 or 2026-12-01T10:00:00Z`,
		} {
			err := run(setup(t), "--created", arg)
			var flagErr *cmdutil.FlagError
			if !errors.As(err, &flagErr) || err.Error() != want {
				t.Errorf("err = %v, want %s", err, want)
			}
		}
	})
}

func TestListJSON(t *testing.T) {
	e := setup(t)
	stubList(e, nil, runtest.Page(runtest.Run(42, "custom:deploy", "main", "MANUAL", "COMPLETED/SUCCESSFUL", created, 62)))
	if err := run(e, "--json", "number,status,conclusion,name,workflowName,event,headBranch,headSha,url,createdAt"); err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	if err := json.Unmarshal(e.Stdout.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"number": float64(42), "status": "completed", "conclusion": "success", "name": "custom: deploy",
		"workflowName": "custom: deploy", "event": "manual", "headBranch": "main", "headSha": "abc123def456",
		"url": "https://bitbucket.org/acme/widgets/pipelines/results/42", "createdAt": "2026-12-01T10:00:00Z"}
	for k, v := range want {
		if got[0][k] != v {
			t.Errorf("%s = %v, want %v", k, got[0][k], v)
		}
	}
}

func TestListNoResults(t *testing.T) {
	e := setup(t)
	stubList(e, nil, runtest.Page())
	err := run(e)
	var noResults cmdutil.NoResultsError
	if !errors.As(err, &noResults) || err.Error() != "no runs found" {
		t.Errorf("err = %v", err)
	}
}
