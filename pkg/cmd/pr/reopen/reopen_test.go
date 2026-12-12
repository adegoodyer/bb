package reopen_test

import (
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/pr/prtest"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
)

func TestReopen(t *testing.T) {
	tests := []struct{ state, wantErr, wantStderr string }{
		{"DECLINED", "Bitbucket can't reopen a declined pull request; create a new one with: bb pr create --head fix-thing", ""},
		{"MERGED", "pull request acme/widgets#12 (Fix the thing) can't be reopened because it was already merged", ""},
		{"OPEN", "", "! Pull request acme/widgets#12 (Fix the thing) is already open\n"},
	}
	for _, tt := range tests {
		t.Run(tt.state, func(t *testing.T) {
			e := prtest.Setup(t, func(pr map[string]any) { pr["state"] = tt.state }).TTY()
			err := cmdtest.Run(root.NewCmdRoot(e.Factory), "pr reopen 12 -R acme/widgets")
			switch {
			case tt.wantErr != "" && (err == nil || err.Error() != tt.wantErr):
				t.Errorf("err = %v, want %q", err, tt.wantErr)
			case tt.wantErr == "" && err != nil:
				t.Errorf("err = %v", err)
			}
			if got := e.Stderr.String(); got != tt.wantStderr {
				t.Errorf("stderr = %q", got)
			}
		})
	}
}
