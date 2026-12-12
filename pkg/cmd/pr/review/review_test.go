package review_test

import (
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/pr/prtest"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

func run(e *cmdtest.Env, args ...string) error {
	return cmdtest.RunArgs(root.NewCmdRoot(e.Factory), append([]string{"pr", "review", "12", "-R", "acme/widgets"}, args...)...)
}

func TestReviewKinds(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		endpoint string // "" = comment only
		comment  string
		want     string
	}{
		{"approve", []string{"-a"}, "approve", "", "✓ Approved pull request acme/widgets#12\n"},
		{"approve with body", []string{"-a", "-b", "LGTM"}, "approve", "LGTM", "✓ Approved pull request acme/widgets#12\n"},
		{"request changes", []string{"-r", "-b", "Please fix"}, "request-changes", "Please fix", "+ Requested changes to pull request acme/widgets#12\n"},
		{"comment", []string{"-c", "-b", "Nice"}, "", "Nice", "- Reviewed pull request acme/widgets#12\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := prtest.Setup(t).TTY()
			var comment map[string]any
			if tt.comment != "" {
				e.HTTP.Register(httpmock.REST("POST", "repositories/acme/widgets/pullrequests/12/comments"), prtest.Capture(&comment, `{"id":1}`))
			}
			if tt.endpoint != "" {
				e.HTTP.Register(httpmock.REST("POST", "repositories/acme/widgets/pullrequests/12/"+tt.endpoint), httpmock.StringResponse(`{}`))
			}
			if err := run(e, tt.args...); err != nil {
				t.Fatal(err)
			}
			if tt.comment != "" && comment["content"].(map[string]any)["raw"] != tt.comment {
				t.Errorf("comment = %v", comment)
			}
			if got := e.Stderr.String(); got != tt.want {
				t.Errorf("stderr = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestReviewUndo(t *testing.T) {
	tests := []struct{ state, endpoint, want string }{
		{"approved", "approve", "✓ Removed your approval from pull request acme/widgets#12\n"},
		{"changes_requested", "request-changes", "✓ Removed your change request from pull request acme/widgets#12\n"},
	}
	for _, tt := range tests {
		t.Run(tt.state, func(t *testing.T) {
			e := prtest.Setup(t, func(pr map[string]any) {
				pr["participants"] = []any{map[string]any{"user": map[string]any{"uuid": "{me}"}, "approved": tt.state == "approved", "state": tt.state}}
			}).TTY()
			e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StringResponse(`{"uuid":"{me}"}`))
			e.HTTP.Register(httpmock.REST("DELETE", "repositories/acme/widgets/pullrequests/12/"+tt.endpoint), httpmock.StatusStringResponse(204, ""))
			if err := run(e, "--undo"); err != nil {
				t.Fatal(err)
			}
			if got := e.Stderr.String(); got != tt.want {
				t.Errorf("stderr = %q", got)
			}
		})
	}
	t.Run("nothing to undo", func(t *testing.T) {
		e := prtest.Setup(t)
		e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StringResponse(`{"uuid":"{me}"}`))
		err := run(e, "--undo")
		if want := "you have not approved or requested changes on acme/widgets#12"; err == nil || err.Error() != want {
			t.Errorf("err = %v", err)
		}
	})
}

func TestReviewFlagErrors(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"-a", "-r"}, "need exactly one of --approve, --request-changes, --comment or --undo"},
		{[]string{"-c"}, "body cannot be blank for comment review"},
		{[]string{"-r"}, "body cannot be blank for request-changes review"},
		{nil, "--approve, --request-changes, or --comment required when not running interactively"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			e := cmdtest.New(t)
			e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
			err := run(e, tt.args...)
			if err == nil || err.Error() != tt.want {
				t.Errorf("err = %v", err)
			}
		})
	}
}

func TestReviewInteractive(t *testing.T) {
	e := prtest.Setup(t).TTY()
	e.Prompter.RegisterSelect("What kind of review do you want to give?", []string{"Comment", "Approve", "Request changes"},
		func(_, _ string, _ []string) (int, error) { return 1, nil })
	e.Prompter.RegisterSelect("Review body", []string{"Open an editor", "Skip"},
		func(_, _ string, _ []string) (int, error) { return 1, nil })
	e.HTTP.Register(httpmock.REST("POST", "repositories/acme/widgets/pullrequests/12/approve"), httpmock.StringResponse(`{}`))

	if err := run(e); err != nil {
		t.Fatal(err)
	}
	if got := e.Stderr.String(); got != "✓ Approved pull request acme/widgets#12\n" {
		t.Errorf("stderr = %q", got)
	}
}
