package ready_test

import (
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/pr/prtest"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

func draft(v bool) func(map[string]any) { return func(pr map[string]any) { pr["draft"] = v } }

func TestReady(t *testing.T) {
	tests := []struct {
		name, args string
		start      bool
		wantDraft  bool
		wantOut    string
	}{
		{"ready", "", true, false, "✓ Pull request acme/widgets#12 is marked as \"ready for review\"\n"},
		{"undo", " --undo", false, true, "✓ Pull request acme/widgets#12 is converted to \"draft\"\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := prtest.Setup(t, draft(tt.start)).TTY()
			var body map[string]any
			e.HTTP.Register(httpmock.REST("PUT", "repositories/acme/widgets/pullrequests/12"), prtest.Capture(&body, prtest.JSON(prtest.PR(draft(tt.wantDraft)))))

			if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "pr ready 12 -R acme/widgets"+tt.args); err != nil {
				t.Fatal(err)
			}
			if body["draft"] != tt.wantDraft || body["title"] != "Fix the thing" {
				t.Errorf("PUT body = %v", body)
			}
			if got := e.Stderr.String(); got != tt.wantOut {
				t.Errorf("stderr = %q, want %q", got, tt.wantOut)
			}
		})
	}
}

func TestReadyAlreadyInState(t *testing.T) {
	tests := []struct {
		args    string
		start   bool
		wantErr string
	}{
		{"", false, "! Pull request acme/widgets#12 is already \"ready for review\"\n"},
		{" --undo", true, "! Pull request acme/widgets#12 is already \"in draft\"\n"},
	}
	for _, tt := range tests {
		t.Run(tt.args, func(t *testing.T) {
			e := prtest.Setup(t, draft(tt.start)).TTY()
			if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "pr ready 12 -R acme/widgets"+tt.args); err != nil {
				t.Fatal(err)
			}
			if got := e.Stderr.String(); got != tt.wantErr {
				t.Errorf("stderr = %q", got)
			}
		})
	}
}

func TestReadyClosedPR(t *testing.T) {
	e := prtest.Setup(t, func(pr map[string]any) { pr["state"] = "DECLINED" })
	err := cmdtest.Run(root.NewCmdRoot(e.Factory), "pr ready 12 -R acme/widgets")
	want := "pull request acme/widgets#12 is closed. Only open pull requests can be marked as \"ready for review\""
	if err == nil || err.Error() != want {
		t.Errorf("err = %v", err)
	}
}
