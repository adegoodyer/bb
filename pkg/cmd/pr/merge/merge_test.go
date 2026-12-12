package merge_test

import (
	"reflect"
	"testing"

	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/pkg/cmd/pr/prtest"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

const allStrategies = `["merge_commit","squash","fast_forward","squash_fast_forward","rebase_fast_forward","rebase_merge"]`

func init() { bitbucket.MergePollInterval = 0 }

func run(e *cmdtest.Env, args ...string) error {
	return cmdtest.RunArgs(root.NewCmdRoot(e.Factory), append([]string{"pr", "merge", "12", "-R", "acme/widgets"}, args...)...)
}

func stubChecks(e *cmdtest.Env, checks string) {
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pullrequests/12/mergeability/checks"), httpmock.StringResponse(`{"values":`+checks+`}`))
}

func stubBranch(e *cmdtest.Env, strategies, def string) {
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/refs/branches/main"),
		httpmock.StringResponse(`{"name":"main","merge_strategies":`+strategies+`,"default_merge_strategy":"`+def+`"}`))
}

func stubMerge(e *cmdtest.Env, got *map[string]any) {
	e.HTTP.Register(httpmock.REST("POST", "repositories/acme/widgets/pullrequests/12/merge"),
		prtest.Capture(got, prtest.JSON(prtest.PR(func(pr map[string]any) { pr["state"] = "MERGED" }))))
}

func setup(t *testing.T, fns ...func(map[string]any)) *cmdtest.Env {
	e := prtest.Setup(t, fns...).TTY()
	stubChecks(e, `[{"type":"git_mergeability_check","blocking":false,"status":"PASSED"}]`)
	stubBranch(e, allStrategies, "merge_commit")
	return e
}

func TestMergeStrategies(t *testing.T) {
	tests := []struct {
		args     []string
		strategy string
		want     string
	}{
		{[]string{"-m"}, "merge_commit", "✓ Merged pull request acme/widgets#12 (Fix the thing)\n"},
		{[]string{"-s"}, "squash", "✓ Squashed and merged pull request acme/widgets#12 (Fix the thing)\n"},
		{[]string{"-r"}, "rebase_fast_forward", "✓ Rebased and merged pull request acme/widgets#12 (Fix the thing)\n"},
		{[]string{"--strategy", "squash_fast_forward"}, "squash_fast_forward", "✓ Squashed and merged pull request acme/widgets#12 (Fix the thing)\n"},
	}
	for _, tt := range tests {
		t.Run(tt.strategy, func(t *testing.T) {
			e := setup(t)
			var body map[string]any
			stubMerge(e, &body)
			if err := run(e, tt.args...); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(body, map[string]any{"merge_strategy": tt.strategy}) {
				t.Errorf("POST body = %v", body)
			}
			if got := e.Stderr.String(); got != tt.want {
				t.Errorf("stderr = %q", got)
			}
		})
	}
}

func TestMergeMessageAndDeleteBranch(t *testing.T) {
	e := setup(t)
	dir := e.GitRepo(t, "origin https://bitbucket.org/acme/widgets.git")
	cmdtest.Git(t, dir, "commit", "--quiet", "--allow-empty", "-m", "init")
	cmdtest.Git(t, dir, "checkout", "--quiet", "-b", "fix-thing")
	var body map[string]any
	stubMerge(e, &body)

	if err := run(e, "-s", "-d", "-t", "Fix the thing (#12)", "-b", "Squashed"); err != nil {
		t.Fatalf("%v\n%s", err, e.Stderr.String())
	}
	want := map[string]any{"merge_strategy": "squash", "close_source_branch": true, "message": "Fix the thing (#12)\n\nSquashed"}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("POST body = %v", body)
	}
	if got := cmdtest.Git(t, dir, "branch", "--show-current"); got != "main" {
		t.Errorf("current branch = %q", got)
	}
	wantErr := "✓ Squashed and merged pull request acme/widgets#12 (Fix the thing)\n✓ Deleted branch fix-thing and switched to branch main\n"
	if got := e.Stderr.String(); got != wantErr {
		t.Errorf("stderr = %q", got)
	}
}

func TestMergeStrategyNotAllowed(t *testing.T) {
	e := prtest.Setup(t)
	stubBranch(e, `["merge_commit"]`, "merge_commit")
	err := run(e, "-s")
	if want := "the squash merge strategy is not allowed for main; allowed: merge_commit"; err == nil || err.Error() != want {
		t.Errorf("err = %v", err)
	}
}

func TestMergeBlockedByChecks(t *testing.T) {
	e := prtest.Setup(t)
	stubBranch(e, allStrategies, "merge_commit")
	// Shapes as returned by Bitbucket (no "key"; standard checks carry check.kind).
	stubChecks(e, `[
		{"type":"pullrequest_state_check","blocking":false,"status":"PASSED"},
		{"type":"git_mergeability_check","blocking":true,"status":"FAILED","reason":"conflict"},
		{"type":"standard_merge_check","blocking":true,"status":"FAILED","check":{"kind":"minimum_approvals"},
		 "requirement":{"minimum_approvals":2},"observed":{"approval_count":1}},
		{"type":"standard_merge_check","blocking":true,"status":"FAILED","check":{"kind":"minimum_successful_builds"},
		 "requirement":{"minimum_successful_builds":1},"observed":{"successful_build_count":0}},
		{"type":"standard_merge_check","blocking":true,"status":"FAILED","check":{"kind":"resolved_tasks"},
		 "requirement":{"unresolved_tasks_allowed":false},"observed":{"unresolved_task_count":3}},
		{"type":"standard_merge_check","blocking":false,"status":"PASSED","check":{"kind":"failed_builds"}}
	]`)
	err := run(e, "-m")
	want := "pull request acme/widgets#12 is not mergeable:\n" +
		"  - it has merge conflicts\n" +
		"  - it needs at least 2 approvals (has 1)\n" +
		"  - it needs at least 1 successful build (has 0)\n" +
		"  - it has 3 unresolved tasks"
	if err == nil || err.Error() != want {
		t.Errorf("err:\n%v\nwant:\n%s", err, want)
	}
}

func TestMergeStateErrors(t *testing.T) {
	tests := []struct {
		name string
		fn   func(map[string]any)
		want string
	}{
		{"merged", func(pr map[string]any) { pr["state"] = "MERGED" }, "pull request acme/widgets#12 (Fix the thing) was already merged"},
		{"declined", func(pr map[string]any) { pr["state"] = "DECLINED" }, "pull request acme/widgets#12 (Fix the thing) is closed and can't be merged"},
		{"draft", func(pr map[string]any) { pr["draft"] = true }, "pull request acme/widgets#12 is still a draft; mark it ready with: bb pr ready 12"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := prtest.Setup(t, tt.fn)
			err := run(e, "-m")
			if err == nil || err.Error() != tt.want {
				t.Errorf("err = %v", err)
			}
		})
	}
}

func TestMergeNeedsStrategyWhenPiped(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	err := run(e)
	if want := "--merge, --rebase, or --squash required when not running interactively"; err == nil || err.Error() != want {
		t.Errorf("err = %v", err)
	}
}

func TestMergeInteractive(t *testing.T) {
	e := prtest.Setup(t).TTY()
	stubChecks(e, `[]`)
	stubBranch(e, `["merge_commit","squash"]`, "squash")
	e.Prompter.RegisterSelect("What merge method would you like to use?", []string{"Create a merge commit", "Squash and merge"},
		func(_, def string, _ []string) (int, error) {
			if def != "Squash and merge" {
				t.Errorf("default = %q", def)
			}
			return 1, nil
		})
	e.Prompter.RegisterConfirm("Delete the branch on Bitbucket?", func(_ string, _ bool) (bool, error) { return false, nil })
	e.Prompter.RegisterSelect("What's next?", []string{"Submit", "Edit commit message", "Cancel"}, func(_, _ string, _ []string) (int, error) { return 0, nil })
	var body map[string]any
	stubMerge(e, &body)

	if err := run(e); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(body, map[string]any{"merge_strategy": "squash"}) {
		t.Errorf("POST body = %v", body)
	}
}

const taskURL = "https://api.bitbucket.org/2.0/repositories/acme/widgets/pullrequests/12/merge/task-status/t1"

func TestMergeAsyncPolls(t *testing.T) {
	e := setup(t)
	e.HTTP.Register(httpmock.REST("POST", "repositories/acme/widgets/pullrequests/12/merge"),
		httpmock.WithHeader(httpmock.StatusStringResponse(202, ""), "Location", taskURL))
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pullrequests/12/merge/task-status/t1"), httpmock.StringResponse(`{"task_status":"PENDING"}`))
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pullrequests/12/merge/task-status/t1"),
		httpmock.StringResponse(`{"task_status":"SUCCESS","merge_result":{"id":12,"state":"MERGED"}}`))

	if err := run(e, "-m"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stderr.String(); got != "✓ Merged pull request acme/widgets#12 (Fix the thing)\n" {
		t.Errorf("stderr = %q", got)
	}
}

func TestMergeQueued(t *testing.T) {
	e := setup(t)
	e.HTTP.Register(httpmock.REST("POST", "repositories/acme/widgets/pullrequests/12/merge"),
		httpmock.WithHeader(httpmock.StatusStringResponse(202, ""), "Location", taskURL))
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pullrequests/12/merge/task-status/t1"),
		httpmock.StringResponse(`{"task_status":"PENDING","queued_pullrequest":{"status":"PROCESSING","rank":1}}`))

	if err := run(e, "-m"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stderr.String(); got != "✓ Pull request acme/widgets#12 will be added to the merge queue for main when ready\n" {
		t.Errorf("stderr = %q", got)
	}
}

func TestMergeAutoFlags(t *testing.T) {
	t.Run("--auto", func(t *testing.T) {
		e := cmdtest.New(t)
		e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
		err := run(e, "--auto", "-m")
		want := "`--auto` is not supported: the Bitbucket API has no auto-merge; on branches with a merge queue, `bb pr merge` queues the pull request"
		if err == nil || err.Error() != want {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("--disable-auto removes from the queue", func(t *testing.T) {
		e := prtest.Setup(t, func(pr map[string]any) { pr["queued"] = true }).TTY()
		e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/merge-queues"),
			httpmock.StringResponse(`{"values":[{"uuid":"{q1}","branch":{"name":"main"}}]}`))
		e.HTTP.Register(httpmock.REST("DELETE", "repositories/acme/widgets/merge-queues/{q1}/queue/12"), httpmock.StatusStringResponse(202, ""))
		if err := run(e, "--disable-auto"); err != nil {
			t.Fatal(err)
		}
		if got := e.Stderr.String(); got != "✓ Removed pull request acme/widgets#12 from the merge queue for main\n" {
			t.Errorf("stderr = %q", got)
		}
	})
	t.Run("--disable-auto when not queued", func(t *testing.T) {
		e := prtest.Setup(t)
		err := run(e, "--disable-auto")
		if want := "pull request acme/widgets#12 is not in a merge queue"; err == nil || err.Error() != want {
			t.Errorf("err = %v", err)
		}
	})
}

func TestMergeMatchHeadCommit(t *testing.T) {
	e := prtest.Setup(t)
	err := run(e, "-m", "--match-head-commit", "999999")
	if want := "head commit of acme/widgets#12 is abc123def456, not 999999"; err == nil || err.Error() != want {
		t.Errorf("err = %v", err)
	}
}
