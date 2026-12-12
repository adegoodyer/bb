package secret_test

import (
	"errors"

	"github.com/adegoodyer/bb/pkg/cmd/pipevar"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/pr/prtest"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

const repoVars = "repositories/acme/widgets/pipelines_config/variables"

const existing = `{"values":[
	{"uuid":"{v1}","key":"API_KEY","secured":true},
	{"uuid":"{v2}","key":"REGION","value":"eu-west-1","secured":false},
	{"uuid":"{v3}","key":"DEPLOY_KEY","secured":true}
]}`

func init() { pipevar.LookupDelay = 0 }

const conflict = `{"type":"error","error":{"message":"A variable with this key already exists"}}`

func setup(t *testing.T) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	return e
}

func stubList(e *cmdtest.Env, path, body string) {
	e.HTTP.Register(httpmock.REST("GET", path), httpmock.StringResponse(body))
}

func run(e *cmdtest.Env, args ...string) error {
	return cmdtest.RunArgs(root.NewCmdRoot(e.Factory), append(append([]string{"secret"}, args...), "-R", "acme/widgets")...)
}

func TestList(t *testing.T) {
	t.Run("piped", func(t *testing.T) {
		e := setup(t)
		stubList(e, repoVars, existing)
		if err := run(e, "list"); err != nil {
			t.Fatal(err)
		}
		if got := e.Stdout.String(); got != "API_KEY\nDEPLOY_KEY\n" {
			t.Errorf("stdout = %q", got)
		}
	})
	t.Run("tty", func(t *testing.T) {
		e := setup(t).TTY()
		stubList(e, repoVars, existing)
		if err := run(e, "list"); err != nil {
			t.Fatal(err)
		}
		if got := e.Stdout.String(); got != "NAME\nAPI_KEY\nDEPLOY_KEY\n" {
			t.Errorf("stdout = %q", got)
		}
	})
	t.Run("none", func(t *testing.T) {
		e := setup(t)
		stubList(e, repoVars, `{"values":[{"uuid":"{v2}","key":"REGION","value":"x","secured":false}]}`)
		err := run(e, "list")
		var noResults cmdutil.NoResultsError
		if !errors.As(err, &noResults) || err.Error() != "no secrets found in acme/widgets" {
			t.Errorf("err = %v", err)
		}
	})
}

func TestSetNew(t *testing.T) {
	e := setup(t).TTY()
	var body map[string]any
	e.HTTP.Register(httpmock.REST("POST", repoVars), prtest.Capture(&body, `{}`))

	if err := run(e, "set", "TOKEN", "-b", "s3cret"); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(body, map[string]any{"key": "TOKEN", "value": "s3cret", "secured": true}) {
		t.Errorf("POST body = %v", body)
	}
	if got := e.Stdout.String(); got != "✓ Set secret TOKEN for acme/widgets\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestSetUpdatesExisting(t *testing.T) {
	e := setup(t)
	e.HTTP.Register(httpmock.REST("POST", repoVars), httpmock.StatusStringResponse(409, conflict))
	stubList(e, repoVars, existing)
	var body map[string]any
	e.HTTP.Register(httpmock.REST("PUT", repoVars+"/{v1}"), prtest.Capture(&body, `{}`))
	e.Stdin.WriteString("from-stdin\n")

	if err := run(e, "set", "API_KEY"); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(body, map[string]any{"key": "API_KEY", "value": "from-stdin", "secured": true}) {
		t.Errorf("PUT body = %v", body)
	}
}

func TestSetConvertsPlainVariable(t *testing.T) {
	e := setup(t).TTY()
	e.HTTP.Register(httpmock.REST("POST", repoVars), httpmock.StatusStringResponse(409, conflict))
	stubList(e, repoVars, existing)
	var body map[string]any
	e.HTTP.Register(httpmock.REST("PUT", repoVars+"/{v2}"), prtest.Capture(&body, `{}`))

	if err := run(e, "set", "REGION", "-b", "us-east-1"); err != nil {
		t.Fatal(err)
	}
	if body["secured"] != true {
		t.Errorf("PUT body = %v", body)
	}
	want := "! REGION was a plain variable; it is now secured and its value can no longer be read\n"
	if got := e.Stderr.String(); got != want {
		t.Errorf("stderr = %q", got)
	}
}

func TestSetPrompt(t *testing.T) {
	e := setup(t).TTY()
	e.Prompter.RegisterPassword("Paste your secret:", func(string) (string, error) { return "typed", nil })
	var body map[string]any
	e.HTTP.Register(httpmock.REST("POST", repoVars), prtest.Capture(&body, `{}`))
	if err := run(e, "set", "NEW"); err != nil {
		t.Fatal(err)
	}
	if body["value"] != "typed" {
		t.Errorf("body = %v", body)
	}
}

func TestSetFromEnvFile(t *testing.T) {
	e := setup(t)
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("# comment\nAPI_KEY=abc\nexport NEW_ONE=\"quoted value\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var put, post map[string]any
	e.HTTP.Register(httpmock.REST("POST", repoVars), httpmock.StatusStringResponse(409, conflict)) // API_KEY exists
	stubList(e, repoVars, existing)
	e.HTTP.Register(httpmock.REST("PUT", repoVars+"/{v1}"), prtest.Capture(&put, `{}`))
	e.HTTP.Register(httpmock.REST("POST", repoVars), prtest.Capture(&post, `{}`)) // NEW_ONE is new

	if err := run(e, "set", "-f", path); err != nil {
		t.Fatal(err)
	}
	if put["value"] != "abc" || post["key"] != "NEW_ONE" || post["value"] != "quoted value" {
		t.Errorf("put = %v, post = %v", put, post)
	}
}

func TestScopes(t *testing.T) {
	t.Run("workspace", func(t *testing.T) {
		e := setup(t)
		stubList(e, "workspaces/acme/pipelines-config/variables", existing)
		if err := run(e, "list", "--org", "acme"); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("environment", func(t *testing.T) {
		e := setup(t).TTY()
		e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/environments"), httpmock.StringResponse(
			`{"values":[{"uuid":"{env-t}","name":"Test"},{"uuid":"{env-p}","name":"Production"}]}`))
		e.HTTP.Register(httpmock.REST("POST", "repositories/acme/widgets/deployments_config/environments/{env-p}/variables"), httpmock.StringResponse(`{}`))
		if err := run(e, "set", "TOKEN", "-b", "x", "-e", "production"); err != nil {
			t.Fatal(err)
		}
		if got := e.Stdout.String(); got != "✓ Set secret TOKEN for acme/widgets environment Production\n" {
			t.Errorf("stdout = %q", got)
		}
	})
}

func TestDelete(t *testing.T) {
	t.Run("secret", func(t *testing.T) {
		e := setup(t).TTY()
		stubList(e, repoVars, existing)
		e.HTTP.Register(httpmock.REST("DELETE", repoVars+"/{v3}"), httpmock.StatusStringResponse(204, ""))
		if err := run(e, "delete", "DEPLOY_KEY"); err != nil {
			t.Fatal(err)
		}
		if got := e.Stdout.String(); got != "✓ Deleted secret DEPLOY_KEY from acme/widgets\n" {
			t.Errorf("stdout = %q", got)
		}
	})
	t.Run("plain variable", func(t *testing.T) {
		e := setup(t)
		stubList(e, repoVars, existing)
		err := run(e, "delete", "REGION")
		if want := "REGION is a variable, not a secret; use: bb variable delete REGION"; err == nil || err.Error() != want {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("missing", func(t *testing.T) {
		e := setup(t)
		for i := 0; i < 4; i++ { // delete retries while Bitbucket's list catches up
			stubList(e, repoVars, existing)
		}
		err := run(e, "delete", "NOPE")
		if want := "no secret named NOPE in acme/widgets"; err == nil || err.Error() != want {
			t.Errorf("err = %v", err)
		}
	})
}
