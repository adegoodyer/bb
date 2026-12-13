package workflow_test

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/adegoodyer/bb/pkg/cmd/pr/prtest"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmd/run/runtest"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

const pipelinesYAML = `image: golang:1.27
pipelines:
  default:
    - step:
        name: Build
        script: [go build ./...]
  branches:
    main:
      - step:
          name: Test
          script: [go test ./...]
    'feature/*':
      - step:
          script: [echo hi]
  pull-requests:
    '**':
      - parallel:
          - step:
              name: Lint
          - step:
              name: Unit tests
  custom:
    deploy:
      - variables:
          - name: ENV
            default: staging
          - name: VERSION
      - step:
          name: Deploy
      - stage:
          name: Verify
          steps:
            - step:
                name: Smoke test
    nightly:
      - step:
          name: Nightly build
`

func setup(t *testing.T) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets"), httpmock.StringResponse(`{"slug":"widgets","mainbranch":{"name":"main"}}`))
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/src/main/bitbucket-pipelines.yml"), httpmock.StringResponse(pipelinesYAML))
	return e
}

func run(e *cmdtest.Env, args ...string) error {
	return cmdtest.RunArgs(root.NewCmdRoot(e.Factory), append(append([]string{"workflow"}, args...), "-R", "acme/widgets")...)
}

func TestListPiped(t *testing.T) {
	e := setup(t)
	if err := run(e, "list"); err != nil {
		t.Fatal(err)
	}
	want := "default\tdefault\n" +
		"branches: main\tbranch\n" +
		"branches: feature/*\tbranch\n" +
		"pull-requests: **\tpull-request\n" +
		"custom: deploy\tcustom\n" +
		"custom: nightly\tcustom\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%q\nwant:\n%q", got, want)
	}
}

func TestListTTY(t *testing.T) {
	e := setup(t).TTY()
	if err := run(e, "list"); err != nil {
		t.Fatal(err)
	}
	if got := strings.Split(e.Stdout.String(), "\n")[0]; got != "NAME                 TYPE" {
		t.Errorf("header = %q", got)
	}
}

func TestListNoFile(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets"), httpmock.StringResponse(`{"slug":"widgets","mainbranch":{"name":"main"}}`))
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/src/main/bitbucket-pipelines.yml"), httpmock.StatusStringResponse(404, `{"error":{"message":"No such file"}}`))
	err := run(e, "list")
	if want := "no bitbucket-pipelines.yml on main in acme/widgets"; err == nil || err.Error() != want {
		t.Errorf("err = %v", err)
	}
}

func TestView(t *testing.T) {
	e := setup(t)
	ago := time.Now().Add(-49 * time.Hour)
	e.HTTP.Register(httpmock.QueryMatcher("GET", "repositories/acme/widgets/pipelines/",
		map[string]string{"target.selector.type": "CUSTOM", "target.selector.pattern": "deploy", "pagelen": "5"}),
		httpmock.StringResponse(runtest.Page(runtest.Run(42, "custom:deploy", "main", "MANUAL", "COMPLETED/SUCCESSFUL", ago, 62))))

	if err := run(e, "view", "deploy"); err != nil {
		t.Fatal(err)
	}
	want := "custom: deploy - bitbucket-pipelines.yml\n" +
		"Type: custom\n\n" +
		"STEPS\n" +
		"Deploy\n" +
		"Verify: Smoke test\n\n" +
		"Recent runs\n" +
		"completed\tsuccess\tmain\tmanual\t42\t1m2s\t" + ago.UTC().Truncate(time.Second).Format(time.RFC3339) + "\n\n" +
		"To see more runs for this pipeline, try: bb run list --workflow deploy\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%q\nwant:\n%q", got, want)
	}
}

func TestViewYAML(t *testing.T) {
	e := setup(t)
	if err := run(e, "view", "custom: nightly", "--yaml"); err != nil {
		t.Fatal(err)
	}
	want := "- step:\n    name: Nightly build\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%q\nwant:\n%q", got, want)
	}
}

func TestViewUnknown(t *testing.T) {
	e := setup(t)
	err := run(e, "view", "release")
	want := `no pipeline named "release"; pipelines: default, branches: main, branches: feature/*, pull-requests: **, custom: deploy, custom: nightly`
	if err == nil || err.Error() != want {
		t.Errorf("err = %v", err)
	}
}

func TestRunCustom(t *testing.T) {
	e := setup(t).TTY()
	var body map[string]any
	e.HTTP.Register(httpmock.REST("POST", "repositories/acme/widgets/pipelines/"),
		prtest.Capture(&body, runtest.JSON(runtest.Run(43, "custom:deploy", "develop", "MANUAL", "PENDING", time.Now(), 0))))

	if err := run(e, "run", "deploy", "--ref", "develop", "-f", "ENV=prod", "-f", "VERSION=1.2"); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"target": map[string]any{"type": "pipeline_ref_target", "ref_type": "branch", "ref_name": "develop",
			"selector": map[string]any{"type": "custom", "pattern": "deploy"}},
		"variables": []any{map[string]any{"key": "ENV", "value": "prod"}, map[string]any{"key": "VERSION", "value": "1.2"}},
	}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("POST body = %v", body)
	}
	if got := e.Stdout.String(); got != "✓ Started custom pipeline deploy on develop (#43)\n\nTo see the run, try: bb run view 43\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestRunPromptsForVariables(t *testing.T) {
	e := setup(t).TTY()
	e.Prompter.RegisterInput("ENV", func(_, def string) (string, error) {
		if def != "staging" {
			t.Errorf("ENV default = %q", def)
		}
		return "staging", nil
	})
	e.Prompter.RegisterInput("VERSION", func(_, _ string) (string, error) { return "2.0", nil })
	var body map[string]any
	e.HTTP.Register(httpmock.REST("POST", "repositories/acme/widgets/pipelines/"),
		prtest.Capture(&body, runtest.JSON(runtest.Run(43, "custom:deploy", "main", "MANUAL", "PENDING", time.Now(), 0))))

	if err := run(e, "run", "deploy"); err != nil {
		t.Fatal(err)
	}
	want := []any{map[string]any{"key": "ENV", "value": "staging"}, map[string]any{"key": "VERSION", "value": "2.0"}}
	if !reflect.DeepEqual(body["variables"], want) {
		t.Errorf("variables = %v", body["variables"])
	}
}

func TestRunErrors(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"run", "release"}, `no custom pipeline named "release"; custom pipelines: deploy, nightly`},
		{[]string{"run", "default"}, `only custom pipelines can be run manually; custom pipelines: deploy, nightly`},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			e := setup(t)
			err := run(e, tt.args...)
			if err == nil || err.Error() != tt.want {
				t.Errorf("err = %v", err)
			}
		})
	}
}

func TestListRefWithSlash(t *testing.T) {
	stub := func(t *testing.T, kind, name string) *cmdtest.Env {
		e := cmdtest.New(t)
		e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
		e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/refs/"+kind+"/"+name), httpmock.StringResponse(`{"target":{"hash":"abc123"}}`))
		e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/src/abc123/bitbucket-pipelines.yml"), httpmock.StringResponse(pipelinesYAML))
		return e
	}
	notFound := httpmock.StatusStringResponse(404, `{"error":{"message":"not found"}}`)
	t.Run("branch", func(t *testing.T) {
		if err := run(stub(t, "branches", "feature/x"), "list", "--ref", "feature/x"); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("tag", func(t *testing.T) {
		e := stub(t, "tags", "release/1")
		e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/refs/branches/release/1"), notFound)
		if err := run(e, "list", "--ref", "release/1"); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("neither", func(t *testing.T) {
		e := cmdtest.New(t)
		e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
		e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/refs/branches/no/pe"), notFound)
		e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/refs/tags/no/pe"), notFound)
		if err := run(e, "list", "--ref", "no/pe"); err == nil || err.Error() != "no bitbucket-pipelines.yml on no/pe in acme/widgets" {
			t.Errorf("err = %v", err)
		}
	})
}
