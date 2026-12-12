package rerun_test

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/adegoodyer/bb/pkg/cmd/pr/prtest"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmd/run/runtest"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

func TestRerun(t *testing.T) {
	e := cmdtest.New(t).TTY()
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	old := runtest.Run(42, "custom:deploy", "main", "MANUAL", "COMPLETED/FAILED", time.Now(), 5)
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pipelines/42"), httpmock.StringResponse(runtest.JSON(old)))
	var body map[string]any
	e.HTTP.Register(httpmock.REST("POST", "repositories/acme/widgets/pipelines/"),
		prtest.Capture(&body, runtest.JSON(runtest.Run(43, "custom:deploy", "main", "MANUAL", "PENDING", time.Now(), 0))))

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "run rerun 42 -R acme/widgets"); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"target": old["target"]}
	if !reflect.DeepEqual(normalise(body), normalise(want)) {
		t.Errorf("POST body = %v\nwant %v", body, want)
	}
	if got := e.Stderr.String(); got != "✓ Requested rerun of run #42 as #43\n" {
		t.Errorf("stderr = %q", got)
	}
}

func TestRerunFailedNotSupported(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	err := cmdtest.Run(root.NewCmdRoot(e.Factory), "run rerun 42 -R acme/widgets --failed")
	want := "Bitbucket's API can't rerun only the failed steps; use `bb run rerun 42` to start a new run"
	if err == nil || err.Error() != want {
		t.Errorf("err = %v", err)
	}
}

// normalise round-trips through JSON so map types compare equal.
func normalise(v any) any {
	var out any
	_ = jsonUnmarshal(runtest.JSON(v), &out)
	return out
}

func jsonUnmarshal(s string, v any) error { return json.Unmarshal([]byte(s), v) }
