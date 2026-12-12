package checks_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/pr/prtest"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

const mixed = `{"values":[
	{"key":"lint","name":"lint","state":"SUCCESSFUL","url":"https://ci/2","created_on":"2026-12-01T10:00:00Z","updated_on":"2026-12-01T10:00:05Z"},
	{"key":"build","name":"build","state":"FAILED","description":"Tests fail","url":"https://ci/1","created_on":"2026-12-01T10:00:00Z","updated_on":"2026-12-01T10:01:02Z"},
	{"key":"deploy","name":"deploy","state":"STOPPED","url":"https://ci/3","created_on":"2026-12-01T10:00:00Z","updated_on":"2026-12-01T10:00:00Z"}
]}`

const allPass = `{"values":[
	{"name":"lint","state":"SUCCESSFUL","url":"https://ci/2","created_on":"2026-12-01T10:00:00Z","updated_on":"2026-12-01T10:00:05Z"},
	{"name":"build","state":"SUCCESSFUL","url":"https://ci/1","created_on":"2026-12-01T10:00:00Z","updated_on":"2026-12-01T10:00:09Z"}
]}`

const pending = `{"values":[{"name":"build","state":"INPROGRESS","url":"https://ci/1","created_on":"2026-12-01T10:00:00Z","updated_on":"2026-12-01T10:00:00Z"}]}`

func stubStatuses(e *cmdtest.Env, body string) {
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pullrequests/12/statuses"), httpmock.StringResponse(body))
}

func run(e *cmdtest.Env, args string) error {
	return cmdtest.Run(root.NewCmdRoot(e.Factory), "pr checks 12 -R acme/widgets "+args)
}

func TestChecksTTY(t *testing.T) {
	e := prtest.Setup(t).TTY()
	stubStatuses(e, mixed)

	err := run(e, "")
	if err != cmdutil.ErrSilent {
		t.Errorf("err = %v, want ErrSilent (exit 1) for a failing check", err)
	}
	want := "Some checks were not successful\n" +
		"1 cancelled, 1 failing, 1 successful, 0 skipped, and 0 pending checks\n\n" +
		"   NAME    DESCRIPTION  ELAPSED  URL\n" +
		"X  build   Tests fail   1m2s     https://ci/1\n" +
		"-  deploy               0s       https://ci/3\n" +
		"✓  lint                 5s       https://ci/2\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
	}
}

func TestChecksPiped(t *testing.T) {
	e := prtest.Setup(t)
	stubStatuses(e, mixed)

	if err := run(e, ""); err != cmdutil.ErrSilent {
		t.Errorf("err = %v", err)
	}
	want := "build\tfail\t1m2s\thttps://ci/1\tTests fail\n" +
		"deploy\tcancel\t0s\thttps://ci/3\t\n" +
		"lint\tpass\t5s\thttps://ci/2\t\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%q\nwant:\n%q", got, want)
	}
}

func TestChecksSummaries(t *testing.T) {
	tests := []struct {
		name, body, first string
		wantErr           error
	}{
		{"all pass", allPass, "All checks were successful", nil},
		{"pending", pending, "Some checks are still pending", cmdutil.ErrPending},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := prtest.Setup(t).TTY()
			stubStatuses(e, tt.body)
			if err := run(e, ""); err != tt.wantErr {
				t.Errorf("err = %v, want %v", err, tt.wantErr)
			}
			if got := strings.Split(e.Stdout.String(), "\n")[0]; got != tt.first {
				t.Errorf("first line = %q", got)
			}
		})
	}
}

func TestChecksNone(t *testing.T) {
	e := prtest.Setup(t)
	stubStatuses(e, `{"values":[]}`)
	err := run(e, "")
	if want := "no checks reported on the 'fix-thing' branch"; err == nil || err.Error() != want {
		t.Errorf("err = %v", err)
	}
}

func TestChecksJSON(t *testing.T) {
	e := prtest.Setup(t)
	stubStatuses(e, mixed)
	if err := run(e, "--json name,bucket,state,link,completedAt --jq .[0]"); err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(e.Stdout.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"bucket": "fail", "completedAt": "2026-12-01T10:01:02Z", "link": "https://ci/1", "name": "build", "state": "FAILURE"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}

func TestChecksWatch(t *testing.T) {
	e := prtest.Setup(t).TTY()
	stubStatuses(e, pending)
	stubStatuses(e, allPass)

	if err := run(e, "--watch -i 0"); err != nil {
		t.Fatal(err)
	}
	if out := e.Stdout.String(); !strings.Contains(out, "All checks were successful") || !strings.Contains(out, "Some checks are still pending") {
		t.Errorf("stdout:\n%s", out)
	}
}

func TestChecksWeb(t *testing.T) {
	e := prtest.Setup(t)
	if err := run(e, "--web"); err != nil {
		t.Fatal(err)
	}
	if want := "https://bitbucket.org/acme/widgets/pull-requests/12"; len(e.Browser.URLs) != 1 || e.Browser.URLs[0] != want {
		t.Errorf("opened %v", e.Browser.URLs)
	}
}
