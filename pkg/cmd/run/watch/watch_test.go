package watch_test

import (
	"strings"
	"testing"
	"time"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmd/run/runtest"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

func setup(t *testing.T) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	return e
}

func stubRun(e *cmdtest.Env, path, state string) {
	run := runtest.Run(42, "default:", "main", "PUSH", state, time.Now(), 5)
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pipelines/"+path), httpmock.StringResponse(runtest.JSON(run)))
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pipelines/{run-42}/steps/"), httpmock.StringResponse(runtest.Page(
		runtest.Step("{s1}", "Build", state, 5))))
}

func run(e *cmdtest.Env, args ...string) error {
	return cmdtest.RunArgs(root.NewCmdRoot(e.Factory), append([]string{"run", "watch", "-R", "acme/widgets"}, args...)...)
}

func TestWatchUntilDone(t *testing.T) {
	tests := []struct {
		final, wantLine string
		args            []string
		wantErr         error
	}{
		{"COMPLETED/SUCCESSFUL", "✓ Run default (#42) completed with 'success'", nil, nil},
		{"COMPLETED/FAILED", "X Run default (#42) completed with 'failure'", []string{"--exit-status"}, cmdutil.ErrSilent},
	}
	for _, tt := range tests {
		t.Run(tt.final, func(t *testing.T) {
			e := setup(t)
			stubRun(e, "42", "IN_PROGRESS")
			stubRun(e, "{run-42}", tt.final)
			err := run(e, append([]string{"42", "-i", "0"}, tt.args...)...)
			if err != tt.wantErr {
				t.Errorf("err = %v, want %v", err, tt.wantErr)
			}
			if !strings.Contains(e.Stdout.String(), tt.wantLine+"\n") {
				t.Errorf("stdout:\n%s\nwant line: %s", e.Stdout.String(), tt.wantLine)
			}
		})
	}
}

func TestWatchAlreadyCompleted(t *testing.T) {
	e := setup(t)
	run42 := runtest.Run(42, "default:", "main", "PUSH", "COMPLETED/SUCCESSFUL", time.Now(), 5)
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pipelines/42"), httpmock.StringResponse(runtest.JSON(run42)))
	if err := run(e, "42"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); got != "Run default (#42) has already completed with 'success'\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestWatchNeedsIDWhenPiped(t *testing.T) {
	e := setup(t)
	err := run(e)
	if want := "run ID required when not running interactively"; err == nil || err.Error() != want {
		t.Errorf("err = %v", err)
	}
}
