package status_test

import (
	"strconv"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

func pr(repo string, id int, title string) string {
	return `{"id":` + itoa(id) + `,"title":"` + title + `","destination":{"repository":{"full_name":"` + repo + `"}}}`
}

func itoa(i int) string { return strconv.Itoa(i) }

func setup(t *testing.T) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	t.Setenv("BB_WORKSPACE", "acme")
	e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StringResponse(`{"uuid":"{me}"}`))
	e.HTTP.Register(httpmock.QueryMatcher("GET", "workspaces/acme/pullrequests/{me}", map[string]string{"state": "OPEN"}),
		httpmock.StringResponse(`{"values":[`+pr("acme/widgets", 12, "Fix the thing")+`,`+pr("acme/gadgets", 3, "Add gadget")+`]}`))
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme"), httpmock.StringResponse(
		`{"values":[{"slug":"widgets","workspace":{"slug":"acme"}},{"slug":"gadgets","workspace":{"slug":"acme"}}]}`))
	return e
}

func stubReviews(e *cmdtest.Env, repo, values string) {
	e.HTTP.Register(httpmock.QueryMatcher("GET", "repositories/"+repo+"/pullrequests", map[string]string{"q": `reviewers.uuid = "{me}" AND state = "OPEN"`}),
		httpmock.StringResponse(`{"values":[`+values+`]}`))
}

func TestStatus(t *testing.T) {
	e := setup(t)
	stubReviews(e, "acme/widgets", "")
	stubReviews(e, "acme/gadgets", pr("acme/gadgets", 9, "Their change"))

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "status"); err != nil {
		t.Fatal(err)
	}
	want := "Your pull requests in acme\n" +
		"  acme/widgets#12  Fix the thing\n" +
		"  acme/gadgets#3   Add gadget\n\n" +
		"Review requests in acme\n" +
		"  acme/gadgets#9  Their change\n" +
		"  Checked the 2 most recently updated repositories\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
	}
}

func TestStatusExcludeAndEmpty(t *testing.T) {
	e := setup(t)
	stubReviews(e, "acme/widgets", "")

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "status -e acme/gadgets"); err != nil {
		t.Fatal(err)
	}
	want := "Your pull requests in acme\n" +
		"  acme/widgets#12  Fix the thing\n\n" +
		"Review requests in acme\n" +
		"  Nothing here ^_^\n" +
		"  Checked the 1 most recently updated repository\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
	}
}

func TestStatusNeedsWorkspace(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	err := cmdtest.Run(root.NewCmdRoot(e.Factory), "status")
	if want := "no workspace given and no default workspace set; use --workspace or set BB_WORKSPACE"; err == nil || err.Error() != want {
		t.Errorf("err = %v", err)
	}
}
