package variable_test

import (
	"github.com/adegoodyer/bb/pkg/cmd/pipevar"
	"reflect"
	"strings"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/pr/prtest"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

const repoVars = "repositories/acme/widgets/pipelines_config/variables"

const existing = `{"values":[
	{"uuid":"{v1}","key":"API_KEY","secured":true},
	{"uuid":"{v2}","key":"REGION","value":"eu-west-1","secured":false},
	{"uuid":"{v3}","key":"STAGE","value":"dev","secured":false}
]}`

func init() { pipevar.LookupDelay = 0 }

const conflict = `{"type":"error","error":{"message":"A variable with this key already exists"}}`

func setup(t *testing.T) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	return e
}

func stubList(e *cmdtest.Env, body string) {
	e.HTTP.Register(httpmock.REST("GET", repoVars), httpmock.StringResponse(body))
}

func run(e *cmdtest.Env, args ...string) error {
	return cmdtest.RunArgs(root.NewCmdRoot(e.Factory), append(append([]string{"variable"}, args...), "-R", "acme/widgets")...)
}

func TestList(t *testing.T) {
	e := setup(t).TTY()
	stubList(e, existing)
	if err := run(e, "list"); err != nil {
		t.Fatal(err)
	}
	want := "NAME    VALUE\nREGION  eu-west-1\nSTAGE   dev\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%q\nwant:\n%q", got, want)
	}
}

func TestListJSON(t *testing.T) {
	e := setup(t)
	stubList(e, existing)
	if err := run(e, "list", "--json", "name,value"); err != nil {
		t.Fatal(err)
	}
	want := `[{"name":"REGION","value":"eu-west-1"},{"name":"STAGE","value":"dev"}]` + "\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout = %s", got)
	}
}

func TestGet(t *testing.T) {
	tests := []struct {
		name, want, wantErr string
	}{
		{"REGION", "eu-west-1\n", ""},
		{"API_KEY", "", "API_KEY is a secret; Bitbucket never returns secret values"},
		{"NOPE", "", "variable NOPE was not found"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := setup(t)
			stubList(e, existing)
			err := run(e, "get", tt.name)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Errorf("err = %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := e.Stdout.String(); got != tt.want {
				t.Errorf("stdout = %q", got)
			}
		})
	}
}

func TestSet(t *testing.T) {
	t.Run("new: create only, no list lookup", func(t *testing.T) {
		e := setup(t).TTY()
		var body map[string]any
		e.HTTP.Register(httpmock.REST("POST", repoVars), prtest.Capture(&body, `{}`))
		if err := run(e, "set", "TIER", "-b", "gold"); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(body, map[string]any{"key": "TIER", "value": "gold", "secured": false}) {
			t.Errorf("POST body = %v", body)
		}
		if got := e.Stdout.String(); got != "✓ Created variable TIER for acme/widgets\n" {
			t.Errorf("stdout = %q", got)
		}
	})
	t.Run("existing: 409 then update", func(t *testing.T) {
		e := setup(t).TTY()
		e.IO.SetStdinTTY(false)
		e.Stdin.WriteString("us-east-1\n")
		e.HTTP.Register(httpmock.REST("POST", repoVars), httpmock.StatusStringResponse(409, conflict))
		stubList(e, existing)
		var body map[string]any
		e.HTTP.Register(httpmock.REST("PUT", repoVars+"/{v2}"), prtest.Capture(&body, `{}`))
		if err := run(e, "set", "REGION"); err != nil {
			t.Fatal(err)
		}
		if body["value"] != "us-east-1" || body["secured"] != false {
			t.Errorf("PUT body = %v", body)
		}
		if got := e.Stdout.String(); got != "✓ Updated variable REGION for acme/widgets\n" {
			t.Errorf("stdout = %q", got)
		}
	})
	t.Run("prompt", func(t *testing.T) {
		e := setup(t).TTY()
		e.Prompter.RegisterInput("Paste your variable:", func(_, _ string) (string, error) { return "typed", nil })
		var body map[string]any
		e.HTTP.Register(httpmock.REST("POST", repoVars), prtest.Capture(&body, `{}`))
		if err := run(e, "set", "NEW"); err != nil {
			t.Fatal(err)
		}
		if body["value"] != "typed" {
			t.Errorf("body = %v", body)
		}
	})
	t.Run("existing secret", func(t *testing.T) {
		e := setup(t)
		e.HTTP.Register(httpmock.REST("POST", repoVars), httpmock.StatusStringResponse(409, conflict))
		stubList(e, existing)
		err := run(e, "set", "API_KEY", "-b", "x")
		want := "API_KEY is a secret in acme/widgets, and Bitbucket can't make a secret plain again; delete it first with: bb secret delete API_KEY"
		if err == nil || err.Error() != want {
			t.Errorf("err = %v", err)
		}
	})
}

func TestDelete(t *testing.T) {
	t.Run("variable", func(t *testing.T) {
		e := setup(t).TTY()
		stubList(e, existing)
		e.HTTP.Register(httpmock.REST("DELETE", repoVars+"/{v3}"), httpmock.StatusStringResponse(204, ""))
		if err := run(e, "delete", "STAGE"); err != nil {
			t.Fatal(err)
		}
		if got := e.Stdout.String(); got != "✓ Deleted variable STAGE from acme/widgets\n" {
			t.Errorf("stdout = %q", got)
		}
	})
	t.Run("waits for a lagging list", func(t *testing.T) {
		e := setup(t)
		stubList(e, `{"values":[]}`)
		stubList(e, existing)
		e.HTTP.Register(httpmock.REST("DELETE", repoVars+"/{v3}"), httpmock.StatusStringResponse(204, ""))
		if err := run(e, "delete", "STAGE"); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("not found after retries", func(t *testing.T) {
		e := setup(t)
		for i := 0; i < 4; i++ {
			stubList(e, `{"values":[]}`)
		}
		if err := run(e, "delete", "NOPE"); err == nil || err.Error() != "variable NOPE was not found" {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("secret", func(t *testing.T) {
		e := setup(t)
		stubList(e, existing)
		err := run(e, "delete", "API_KEY")
		if want := "API_KEY is a secret, not a variable; use: bb secret delete API_KEY"; err == nil || err.Error() != want {
			t.Errorf("err = %v", err)
		}
	})
}

// A redirect would turn the POST into a GET (Go follows 301/302 that way), which
// would look like success without creating anything. bb must fail instead.
func TestSetFailsWhenRedirected(t *testing.T) {
	e := setup(t)
	e.HTTP.Register(httpmock.REST("POST", repoVars), httpmock.WithHeader(
		httpmock.StatusStringResponse(301, ""), "Location", "https://api.bitbucket.org/2.0/"+repoVars+"/"))
	err := run(e, "set", "TIER", "-b", "gold")
	want := "Bitbucket redirected POST " + "https://api.bitbucket.org/2.0/" + repoVars + " to https://api.bitbucket.org/2.0/" + repoVars + "/; refusing to follow it as a GET"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("err = %v\nwant it to contain: %s", err, want)
	}
}
