package cancel_test

import (
	"testing"
	"time"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmd/run/runtest"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

func setup(t *testing.T, state string) *cmdtest.Env {
	e := cmdtest.New(t).TTY()
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pipelines/42"),
		httpmock.StringResponse(runtest.JSON(runtest.Run(42, "default:", "main", "PUSH", state, time.Now(), 5))))
	return e
}

func TestCancel(t *testing.T) {
	e := setup(t, "IN_PROGRESS")
	e.HTTP.Register(httpmock.REST("POST", "repositories/acme/widgets/pipelines/{run-42}/stopPipeline"), httpmock.StatusStringResponse(204, ""))
	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "run cancel 42 -R acme/widgets"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stderr.String(); got != "✓ Request to cancel run #42 submitted.\n" {
		t.Errorf("stderr = %q", got)
	}
}

func TestCancelCompleted(t *testing.T) {
	e := setup(t, "COMPLETED/SUCCESSFUL")
	err := cmdtest.Run(root.NewCmdRoot(e.Factory), "run cancel 42 -R acme/widgets")
	if want := "cannot cancel run #42: it has already completed"; err == nil || err.Error() != want {
		t.Errorf("err = %v", err)
	}
}
