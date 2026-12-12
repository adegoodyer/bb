package status_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/pr/prtest"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

func setup(t *testing.T) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StringResponse(`{"uuid":"{me}"}`))
	return e
}

func stubQuery(e *cmdtest.Env, q, values string) {
	e.HTTP.Register(httpmock.QueryMatcher("GET", "repositories/acme/widgets/pullrequests", map[string]string{"q": q}),
		httpmock.StringResponse(`{"values":`+values+`}`))
}

func stubPR(e *cmdtest.Env, id int, title, branch, statuses string, fns ...func(map[string]any)) {
	pr := prtest.PR(append([]func(map[string]any){func(pr map[string]any) {
		pr["id"], pr["title"] = id, title
		pr["source"].(map[string]any)["branch"] = map[string]any{"name": branch}
	}}, fns...)...)
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pullrequests/"+itoa(id)), httpmock.StringResponse(prtest.JSON(pr)))
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pullrequests/"+itoa(id)+"/statuses"), httpmock.StringResponse(`{"values":`+statuses+`}`))
}

func itoa(i int) string { b, _ := json.Marshal(i); return string(b) }

func approved(pr map[string]any) {
	pr["participants"] = []any{map[string]any{"user": map[string]any{"uuid": "{x}"}, "approved": true, "state": "approved"}}
}

func needsReview(pr map[string]any) {
	pr["reviewers"] = []any{map[string]any{"uuid": "{me}"}}
}

const (
	qCurrent = `source.branch.name = "fix-thing" AND state = "OPEN"`
	qMine    = `author.uuid = "{me}" AND state = "OPEN"`
	qReview  = `reviewers.uuid = "{me}" AND state = "OPEN"`
)

func TestStatusInRepo(t *testing.T) {
	e := setup(t).TTY()
	dir := e.GitRepo(t, "origin git@bitbucket.org:acme/widgets.git")
	cmdtest.Git(t, dir, "checkout", "--quiet", "-b", "fix-thing")
	stubQuery(e, qCurrent, `[{"id":12}]`)
	stubQuery(e, qMine, `[{"id":12},{"id":14}]`)
	stubQuery(e, qReview, `[{"id":9}]`)
	stubPR(e, 12, "Fix the thing", "fix-thing", `[{"state":"SUCCESSFUL"}]`, approved)
	stubPR(e, 14, "Add widgets", "widgets", `[{"state":"FAILED"},{"state":"SUCCESSFUL"}]`)
	stubPR(e, 9, "Their change", "theirs", `[]`, needsReview)

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "pr status"); err != nil {
		t.Fatal(err)
	}
	want := "\nRelevant pull requests in acme/widgets\n\n" +
		"Current branch\n" +
		"  #12  Fix the thing [fix-thing]\n" +
		"  ✓ Checks passing - ✓ Approved\n\n" +
		"Created by you\n" +
		"  #12  Fix the thing [fix-thing]\n" +
		"  ✓ Checks passing - ✓ Approved\n" +
		"  #14  Add widgets [widgets]\n" +
		"  × 1/2 checks failing\n\n" +
		"Requesting a code review from you\n" +
		"  #9  Their change [theirs]\n" +
		"  - Review required\n\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
	}
}

func TestStatusWithRepoFlagSkipsCurrentBranch(t *testing.T) {
	e := setup(t)
	t.Chdir(t.TempDir())
	stubQuery(e, qMine, `[]`)
	stubQuery(e, qReview, `[]`)

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "pr status -R acme/widgets"); err != nil {
		t.Fatal(err)
	}
	want := "\nRelevant pull requests in acme/widgets\n\n" +
		"Created by you\n  You have no open pull requests\n\n" +
		"Requesting a code review from you\n  You have no pull requests to review\n\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%q\nwant:\n%q", got, want)
	}
}

func TestStatusNoPRForCurrentBranch(t *testing.T) {
	e := setup(t)
	dir := e.GitRepo(t, "origin git@bitbucket.org:acme/widgets.git")
	cmdtest.Git(t, dir, "checkout", "--quiet", "-b", "fix-thing")
	stubQuery(e, qCurrent, `[]`)
	stubQuery(e, `source.branch.name = "fix-thing"`, `[]`)
	stubQuery(e, qMine, `[]`)
	stubQuery(e, qReview, `[]`)

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "pr status"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); !strings.Contains(got, "Current branch\n  There is no pull request associated with [fix-thing]\n") {
		t.Errorf("stdout:\n%s", got)
	}
}

func TestStatusConflicts(t *testing.T) {
	e := setup(t)
	t.Chdir(t.TempDir())
	stubQuery(e, qMine, `[{"id":14}]`)
	stubQuery(e, qReview, `[]`)
	stubPR(e, 14, "Add widgets", "widgets", `[]`)
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pullrequests/14/mergeability/checks"),
		httpmock.StringResponse(`{"values":[{"type":"git_mergeability_check","blocking":true,"status":"FAILED","reason":"conflict"}]}`))

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "pr status -R acme/widgets -c"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); !strings.Contains(got, "  #14  Add widgets [widgets]\n  × Merge conflicts\n") {
		t.Errorf("stdout:\n%s", got)
	}
}

func TestStatusJSON(t *testing.T) {
	e := setup(t)
	t.Chdir(t.TempDir())
	stubQuery(e, qMine, `[{"id":14}]`)
	stubQuery(e, qReview, `[]`)
	stubPR(e, 14, "Add widgets", "widgets", `[]`)

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "pr status -R acme/widgets --json number,title"); err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(e.Stdout.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"currentBranch": nil,
		"createdBy":     []any{map[string]any{"number": float64(14), "title": "Add widgets"}},
		"needsReview":   []any{},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}
