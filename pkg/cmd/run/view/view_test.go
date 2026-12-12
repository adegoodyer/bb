package view_test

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

func setup(t *testing.T, state string) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	run := runtest.Run(42, "default:", "main", "PUSH", state, time.Now().Add(-49*time.Hour), 68)
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pipelines/42"), httpmock.StringResponse(runtest.JSON(run)))
	return e
}

func stubSteps(e *cmdtest.Env) {
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pipelines/{run-42}/steps/"), httpmock.StringResponse(runtest.Page(
		runtest.Step("{s1}", "Build", "COMPLETED/SUCCESSFUL", 6),
		runtest.Step("{s2}", "Test", "COMPLETED/FAILED", 62),
	)))
}

func run(e *cmdtest.Env, args ...string) error {
	return cmdtest.RunArgs(root.NewCmdRoot(e.Factory), append([]string{"run", "view", "-R", "acme/widgets"}, args...)...)
}

func TestView(t *testing.T) {
	e := setup(t, "COMPLETED/FAILED")
	stubSteps(e)
	if err := run(e, "42"); err != nil {
		t.Fatal(err)
	}
	want := "\nX main default · #42\n" +
		"Triggered via push about 2 days ago\n\n" +
		"STEPS\n" +
		"✓ Build in 6s\n" +
		"X Test in 1m2s\n\n" +
		"For more information about a step, try: bb run view 42 --job=<step name>\n" +
		"View this run on Bitbucket: https://bitbucket.org/acme/widgets/pipelines/results/42\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
	}
}

func TestViewIDForms(t *testing.T) {
	for _, id := range []string{"#42", "https://bitbucket.org/acme/widgets/pipelines/results/42"} {
		t.Run(id, func(t *testing.T) {
			e := setup(t, "COMPLETED/SUCCESSFUL")
			if err := run(e, id, "--json", "number"); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestViewBuildNumberFallsBackToList(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pipelines/42"), httpmock.StatusStringResponse(404, `{"error":{"message":"not found"}}`))
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pipelines/"), httpmock.StringResponse(runtest.Page(
		runtest.Run(43, "default:", "main", "PUSH", "COMPLETED/SUCCESSFUL", time.Now(), 1),
		runtest.Run(42, "default:", "main", "PUSH", "COMPLETED/SUCCESSFUL", time.Now(), 1),
	)))
	if err := run(e, "42", "--json", "number,id"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); got != `{"id":"{run-42}","number":42}`+"\n" {
		t.Errorf("stdout = %s", got)
	}
}

func stubLogs(e *cmdtest.Env, failedOnly bool) {
	if !failedOnly {
		e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pipelines/{run-42}/steps/{s1}/log"), httpmock.StringResponse("go build ./...\nok\n"))
	}
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pipelines/{run-42}/steps/{s2}/log"), httpmock.StringResponse("go test ./...\nFAIL\n"))
}

func TestViewLogs(t *testing.T) {
	tests := []struct {
		args       []string
		failedOnly bool
		want       string
	}{
		{[]string{"42", "--log"}, false, "Build\tgo build ./...\nBuild\tok\nTest\tgo test ./...\nTest\tFAIL\n"},
		{[]string{"42", "--log-failed"}, true, "Test\tgo test ./...\nTest\tFAIL\n"},
		{[]string{"42", "--log", "--job", "Test"}, true, "Test\tgo test ./...\nTest\tFAIL\n"},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			e := setup(t, "COMPLETED/FAILED")
			stubSteps(e)
			stubLogs(e, tt.failedOnly)
			if err := run(e, tt.args...); err != nil {
				t.Fatal(err)
			}
			if got := e.Stdout.String(); got != tt.want {
				t.Errorf("stdout:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

func TestViewJobNotFound(t *testing.T) {
	e := setup(t, "COMPLETED/FAILED")
	stubSteps(e)
	err := run(e, "42", "--job", "Deploy")
	if want := `no step named "Deploy" in run #42; steps: Build, Test`; err == nil || err.Error() != want {
		t.Errorf("err = %v", err)
	}
}

func TestViewExitStatus(t *testing.T) {
	e := setup(t, "COMPLETED/FAILED")
	stubSteps(e)
	if err := run(e, "42", "--exit-status"); err != cmdutil.ErrSilent {
		t.Errorf("err = %v, want ErrSilent", err)
	}
}

func TestViewWeb(t *testing.T) {
	e := setup(t, "COMPLETED/SUCCESSFUL")
	if err := run(e, "42", "--web"); err != nil {
		t.Fatal(err)
	}
	if want := "https://bitbucket.org/acme/widgets/pipelines/results/42"; len(e.Browser.URLs) != 1 || e.Browser.URLs[0] != want {
		t.Errorf("opened %v", e.Browser.URLs)
	}
}

func TestViewJSONJobs(t *testing.T) {
	e := setup(t, "COMPLETED/FAILED")
	stubSteps(e)
	if err := run(e, "42", "--json", "jobs", "--jq", ".jobs[] | .name + \" \" + .conclusion"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); got != "Build success\nTest failure\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestViewNeedsIDWhenPiped(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	err := run(e)
	if want := "run ID required when not running interactively"; err == nil || err.Error() != want {
		t.Errorf("err = %v", err)
	}
}

func TestViewPromptsForRun(t *testing.T) {
	e := cmdtest.New(t).TTY()
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	stubSteps(e)
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pipelines/"), httpmock.StringResponse(runtest.Page(
		runtest.Run(43, "custom:deploy", "main", "MANUAL", "IN_PROGRESS", time.Now(), 0),
		runtest.Run(42, "default:", "main", "PUSH", "COMPLETED/SUCCESSFUL", time.Now(), 1),
	)))
	e.Prompter.RegisterSelect("Select a run", []string{"* custom: deploy [main] #43", "✓ default [main] #42"},
		func(_, _ string, _ []string) (int, error) { return 1, nil })
	if err := run(e); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(e.Stdout.String(), "· #42") {
		t.Errorf("stdout:\n%s", e.Stdout.String())
	}
}
