package close_test

import (
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/pr/prtest"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

func run(e *cmdtest.Env, args string) error {
	return cmdtest.Run(root.NewCmdRoot(e.Factory), "pr close 12 -R acme/widgets"+args)
}

func TestClose(t *testing.T) {
	e := prtest.Setup(t).TTY()
	e.HTTP.Register(httpmock.REST("POST", "repositories/acme/widgets/pullrequests/12/decline"), httpmock.StringResponse(`{}`))

	if err := run(e, ""); err != nil {
		t.Fatal(err)
	}
	if got := e.Stderr.String(); got != "✓ Closed pull request acme/widgets#12 (Fix the thing)\n" {
		t.Errorf("stderr = %q", got)
	}
}

func TestCloseWithComment(t *testing.T) {
	e := prtest.Setup(t)
	var comment map[string]any
	e.HTTP.Register(httpmock.REST("POST", "repositories/acme/widgets/pullrequests/12/comments"), prtest.Capture(&comment, `{"id":5}`))
	e.HTTP.Register(httpmock.REST("POST", "repositories/acme/widgets/pullrequests/12/decline"), httpmock.StringResponse(`{}`))

	if err := cmdtest.RunArgs(root.NewCmdRoot(e.Factory), "pr", "close", "12", "-R", "acme/widgets", "-c", "Superseded by #13"); err != nil {
		t.Fatal(err)
	}
	if comment["content"].(map[string]any)["raw"] != "Superseded by #13" {
		t.Errorf("comment = %v", comment)
	}
	if e.HTTP.Requests[1].URL.Path != "/2.0/repositories/acme/widgets/pullrequests/12/comments" {
		t.Errorf("comment not posted before declining")
	}
}

func TestCloseAlreadyClosedOrMerged(t *testing.T) {
	t.Run("declined", func(t *testing.T) {
		e := prtest.Setup(t, func(pr map[string]any) { pr["state"] = "DECLINED" }).TTY()
		if err := run(e, ""); err != nil {
			t.Fatal(err)
		}
		if got := e.Stderr.String(); got != "! Pull request acme/widgets#12 (Fix the thing) is already closed\n" {
			t.Errorf("stderr = %q", got)
		}
	})
	t.Run("merged", func(t *testing.T) {
		e := prtest.Setup(t, func(pr map[string]any) { pr["state"] = "MERGED" })
		err := run(e, "")
		want := "pull request acme/widgets#12 (Fix the thing) can't be closed because it was already merged"
		if err == nil || err.Error() != want {
			t.Errorf("err = %v", err)
		}
	})
}

func TestCloseDeleteBranch(t *testing.T) {
	e := prtest.Setup(t).TTY()
	dir := e.GitRepo(t, "origin https://bitbucket.org/acme/widgets.git")
	cmdtest.Git(t, dir, "commit", "--quiet", "--allow-empty", "-m", "init")
	cmdtest.Git(t, dir, "checkout", "--quiet", "-b", "fix-thing")
	e.HTTP.Register(httpmock.REST("POST", "repositories/acme/widgets/pullrequests/12/decline"), httpmock.StringResponse(`{}`))
	e.HTTP.Register(httpmock.REST("DELETE", "repositories/acme/widgets/refs/branches/fix-thing"), httpmock.StatusStringResponse(204, ""))

	if err := run(e, " --delete-branch"); err != nil {
		t.Fatalf("%v\n%s", err, e.Stderr.String())
	}
	if got := cmdtest.Git(t, dir, "branch", "--show-current"); got != "main" {
		t.Errorf("current branch = %q, want main", got)
	}
	if got := cmdtest.Git(t, dir, "branch", "--list", "fix-thing"); got != "" {
		t.Errorf("local branch not deleted: %q", got)
	}
	want := "✓ Closed pull request acme/widgets#12 (Fix the thing)\n✓ Deleted branch fix-thing and switched to branch main\n"
	if got := e.Stderr.String(); got != want {
		t.Errorf("stderr = %q", got)
	}
}

func TestCloseDeleteBranchOfForkSkipsRemote(t *testing.T) {
	e := prtest.Setup(t, func(pr map[string]any) {
		pr["source"].(map[string]any)["repository"] = map[string]any{"full_name": "monalisa/widgets"}
	}).TTY()
	t.Chdir(t.TempDir())
	e.HTTP.Register(httpmock.REST("POST", "repositories/acme/widgets/pullrequests/12/decline"), httpmock.StringResponse(`{}`))

	if err := run(e, " -d"); err != nil {
		t.Fatal(err)
	}
	want := "✓ Closed pull request acme/widgets#12 (Fix the thing)\n! Skipped deleting the remote branch of a pull request from a fork\n"
	if got := e.Stderr.String(); got != want {
		t.Errorf("stderr = %q", got)
	}
}

func TestCloseRequiresArgument(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "pr close -R acme/widgets"); err == nil {
		t.Error("expected an error without a pull request argument")
	}
}
