package schedule_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/pr/prtest"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

const (
	path     = "repositories/acme/widgets/pipelines_config/schedules"
	nightly  = "aaaa1111-0000-4000-8000-000000000001"
	weekday  = "aaaa2222-0000-4000-8000-000000000002"
	monthEnd = "cccc3333-0000-4000-8000-000000000003"
)

const pipelinesYAML = `pipelines:
  default:
    - step: {name: Build}
  branches:
    main:
      - step: {name: Test}
    'feature/*':
      - step: {name: Test}
  tags:
    'v*':
      - step: {name: Release}
  custom:
    deploy:
      - variables:
          - name: ENV
            default: staging
          - name: VERSION
      - step: {name: Deploy}
    nightly:
      - step: {name: Nightly}
`

func setup(t *testing.T) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	return e
}

func run(e *cmdtest.Env, args ...string) error {
	return cmdtest.RunArgs(root.NewCmdRoot(e.Factory), append(append([]string{"schedule"}, args...), "-R", "acme/widgets")...)
}

func schedule(id, typ, pattern, branch, cron string, enabled bool) map[string]any {
	return map[string]any{
		"uuid": "{" + id + "}", "enabled": enabled, "cron_pattern": cron,
		"target":     map[string]any{"type": "pipeline_ref_target", "ref_type": "branch", "ref_name": branch, "selector": map[string]any{"type": typ, "pattern": pattern}},
		"created_on": "2026-12-01T10:00:00.5Z", "updated_on": "2026-12-02T10:00:00.5Z",
	}
}

func stubList(e *cmdtest.Env) {
	e.HTTP.Register(httpmock.REST("GET", path), httpmock.StringResponse(prtest.JSON(map[string]any{"values": []any{
		schedule(nightly, "custom", "nightly", "main", "0 0 3 * * ? *", true),
		schedule(weekday, "default", "", "develop", "0 30 18 ? * MON-FRI *", false),
		schedule(monthEnd, "branches", "main", "main", "0 0 9 L * ? *", true),
	}})))
}

func TestList(t *testing.T) {
	t.Run("piped", func(t *testing.T) {
		e := setup(t)
		stubList(e)
		if err := run(e, "ls"); err != nil {
			t.Fatal(err)
		}
		want := nightly + "\tcustom: nightly\tmain\t0 3 * * *\tenabled\n" +
			weekday + "\tdefault\tdevelop\t30 18 * * 1-5\tdisabled\n" +
			monthEnd + "\tbranches: main\tmain\t0 0 9 L * ? *\tenabled\n"
		if got := e.Stdout.String(); got != want {
			t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
		}
	})
	t.Run("terminal", func(t *testing.T) {
		e := setup(t).TTY()
		stubList(e)
		if err := run(e, "list"); err != nil {
			t.Fatal(err)
		}
		want := "ID        PIPELINE         BRANCH   CRON (UTC)     STATUS\n" +
			"aaaa1111  custom: nightly  main     0 3 * * *      enabled\n" +
			"aaaa2222  default          develop  30 18 * * 1-5  disabled\n" +
			"cccc3333  branches: main   main     0 0 9 L * ? *  enabled\n"
		if got := e.Stdout.String(); got != want {
			t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
		}
	})
	t.Run("json", func(t *testing.T) {
		e := setup(t)
		stubList(e)
		if err := run(e, "list", "--json", "branch,createdAt,cron,cronPattern,enabled,id,pipeline,updatedAt"); err != nil {
			t.Fatal(err)
		}
		var got []map[string]any
		if err := json.Unmarshal(e.Stdout.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		want := map[string]any{"branch": "develop", "createdAt": "2026-12-01T10:00:00Z", "cron": "30 18 * * 1-5", "cronPattern": "0 30 18 ? * MON-FRI *",
			"enabled": false, "id": weekday, "pipeline": "default", "updatedAt": "2026-12-02T10:00:00Z"}
		if len(got) != 3 || !reflect.DeepEqual(got[1], want) {
			t.Errorf("got %v, want %v second", got, want)
		}
	})
	t.Run("none", func(t *testing.T) {
		e := setup(t)
		e.HTTP.Register(httpmock.REST("GET", path), httpmock.StringResponse(`{"values":[]}`))
		var none cmdutil.NoResultsError
		if err := run(e, "list"); !errors.As(err, &none) || err.Error() != "no schedules found in acme/widgets" {
			t.Errorf("err = %v", err)
		}
	})
}

func stubYAML(e *cmdtest.Env, branch string) {
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/src/"+branch+"/bitbucket-pipelines.yml"), httpmock.StringResponse(pipelinesYAML))
}

func stubMain(e *cmdtest.Env) {
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets"), httpmock.StringResponse(`{"slug":"widgets","mainbranch":{"name":"main"}}`))
	stubYAML(e, "main")
}

func TestCreate(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		branch   string // "" for the main branch
		cron     string
		selector map[string]any
		enabled  bool
	}{
		{"custom", []string{"nightly", "--cron", "0 3 * * *"}, "", "0 0 3 * * ? *", map[string]any{"type": "custom", "pattern": "nightly"}, true},
		{"on a branch, disabled", []string{"custom: nightly", "--cron", "30 18 * * 1-5", "-r", "develop", "--disabled"}, "develop", "0 30 18 ? * MON-FRI *", map[string]any{"type": "custom", "pattern": "nightly"}, false},
		{"default, Quartz", []string{"default", "--cron", "0 0 9 L * ? *"}, "", "0 0 9 L * ? *", map[string]any{"type": "default"}, true},
		{"branch", []string{"branches: main", "--cron", "0 3 * * *"}, "", "0 0 3 * * ? *", map[string]any{"type": "branches", "pattern": "main"}, true},
		{"branch pattern", []string{"feature/*", "--cron", "0 3 * * *", "--ref", "develop"}, "develop", "0 0 3 * * ? *", map[string]any{"type": "branches", "pattern": "feature/*"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := setup(t)
			branch := tt.branch
			if branch == "" {
				branch = "main"
				stubMain(e)
			} else {
				stubYAML(e, branch)
			}
			var body map[string]any
			e.HTTP.Register(httpmock.REST("POST", path), prtest.Capture(&body, prtest.JSON(schedule(nightly, "custom", "nightly", branch, tt.cron, tt.enabled))))
			if err := run(e, append([]string{"create"}, tt.args...)...); err != nil {
				t.Fatal(err)
			}
			want := map[string]any{"cron_pattern": tt.cron, "enabled": tt.enabled,
				"target": map[string]any{"type": "pipeline_ref_target", "ref_type": "branch", "ref_name": branch, "selector": tt.selector}}
			if !reflect.DeepEqual(body, want) {
				t.Errorf("body = %v\nwant   %v", body, want)
			}
			if got := e.Stdout.String(); got != nightly+"\n" {
				t.Errorf("stdout = %q", got)
			}
		})
	}
}

func TestCreateTTY(t *testing.T) {
	e := setup(t).TTY()
	stubMain(e)
	e.HTTP.Register(httpmock.REST("POST", path), httpmock.StringResponse(prtest.JSON(schedule(nightly, "custom", "deploy", "main", "0 0 3 ? * MON-FRI *", false))))
	if err := run(e, "create", "deploy", "--cron", "0 3 * * 1-5", "--disabled"); err != nil {
		t.Fatal(err)
	}
	want := "✓ Created schedule aaaa1111 for custom: deploy on main: 0 3 * * 1-5 (UTC)\n" +
		"It's disabled; to turn it on, run: bb schedule enable aaaa1111\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
	}
	if got, want := e.Stderr.String(), "! Schedules can't set variables; using the defaults of ENV, VERSION\n"; got != want {
		t.Errorf("stderr = %q, want %q", got, want)
	}
}

func TestCreateErrors(t *testing.T) {
	tests := []struct {
		name  string
		args  []string
		stubs func(*cmdtest.Env)
		want  string
		flag  bool
	}{
		{"no pipeline", []string{"--cron", "0 3 * * *"}, nil, "pipeline name required; see: bb workflow list", true},
		{"no cron", []string{"nightly"}, nil, "`--cron` is required", true},
		{"bad cron", []string{"nightly", "--cron", "0 25 * * *"}, nil, `invalid argument "0 25 * * *" for "--cron" flag: invalid hour "25": must be from 0 to 23`, true},
		{"unknown pipeline", []string{"nope", "--cron", "0 3 * * *"}, stubMain,
			`no pipeline named "nope"; pipelines: default, branches: main, branches: feature/*, tags: v*, custom: deploy, custom: nightly`, false},
		{"branch pattern without --ref", []string{"feature/*", "--cron", "0 3 * * *"}, stubMain, "`--ref` is required for branches: feature/*", true},
		{"tag pipeline", []string{"tags: v*", "--cron", "0 3 * * *"}, stubMain, "tags: v* can't be scheduled: only default, branch and custom pipelines can", false},
		{"rejected by Bitbucket", []string{"nightly", "--cron", "0 0 3 1 * 2 *"}, func(e *cmdtest.Env) {
			stubMain(e)
			e.HTTP.Register(httpmock.REST("POST", path), httpmock.StatusStringResponse(400, `{"error":{"message":"Bad request","detail":"HttpResponseSummary{bodyAsString={\"errors\":[\"expression is not a valid QUARTZ CRON expression\"]}}"}}`))
		}, `Bitbucket rejected the schedule: "0 0 3 1 * 2 *" isn't a valid Quartz expression`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := setup(t)
			if tt.stubs != nil {
				tt.stubs(e)
			}
			err := run(e, append([]string{"create"}, tt.args...)...)
			var flagErr *cmdutil.FlagError
			if err == nil || err.Error() != tt.want || errors.As(err, &flagErr) != tt.flag {
				t.Errorf("err = %v (flag error: %v)\nwant  %s", err, errors.As(err, &flagErr), tt.want)
			}
		})
	}
}

func TestEnableDisable(t *testing.T) {
	for verb, want := range map[string]string{
		"enable":  "✓ Enabled schedule aaaa1111 for custom: nightly on main\n",
		"disable": "✓ Disabled schedule aaaa1111 for custom: nightly on main\n",
	} {
		t.Run(verb, func(t *testing.T) {
			e := setup(t).TTY()
			stubList(e)
			var body map[string]any
			e.HTTP.Register(httpmock.REST("PUT", path+"/{"+nightly+"}"), prtest.Capture(&body, `{}`))
			if err := run(e, verb, "aaaa1"); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(body, map[string]any{"enabled": verb == "enable"}) {
				t.Errorf("body = %v", body)
			}
			if got := e.Stdout.String(); got != want {
				t.Errorf("stdout = %q, want %q", got, want)
			}
		})
	}
}

func TestEnableAsksWhich(t *testing.T) {
	e := setup(t).TTY()
	stubList(e)
	e.Prompter.RegisterSelect("Select a schedule", []string{
		"custom: nightly on main: 0 3 * * * [enabled] aaaa1111",
		"default on develop: 30 18 * * 1-5 [disabled] aaaa2222",
		"branches: main on main: 0 0 9 L * ? * [enabled] cccc3333",
	}, func(_, _ string, _ []string) (int, error) { return 1, nil })
	e.HTTP.Register(httpmock.REST("PUT", path+"/{"+weekday+"}"), httpmock.StringResponse(`{}`))
	if err := run(e, "enable"); err != nil {
		t.Fatal(err)
	}
}

func TestDelete(t *testing.T) {
	// A full ID, with or without braces, is fetched directly.
	stubGet := func(e *cmdtest.Env) {
		e.HTTP.Register(httpmock.REST("GET", path+"/{"+nightly+"}"), httpmock.StringResponse(prtest.JSON(schedule(nightly, "custom", "nightly", "main", "0 0 3 * * ? *", true))))
	}
	stubDelete := func(e *cmdtest.Env) {
		e.HTTP.Register(httpmock.REST("DELETE", path+"/{"+nightly+"}"), httpmock.StatusStringResponse(204, ""))
	}
	t.Run("--yes", func(t *testing.T) {
		for _, id := range []string{nightly, "{" + nightly + "}"} {
			e := setup(t)
			stubGet(e)
			stubDelete(e)
			if err := run(e, "delete", id, "--yes"); err != nil {
				t.Fatal(err)
			}
			if got := e.Stdout.String(); got != "" {
				t.Errorf("stdout = %q", got)
			}
		}
	})
	t.Run("confirmed", func(t *testing.T) {
		e := setup(t).TTY()
		stubGet(e)
		stubDelete(e)
		e.Prompter.RegisterConfirm("Delete the schedule for custom: nightly on main (0 3 * * *)?", func(_ string, def bool) (bool, error) {
			if def {
				t.Error("the default should be No")
			}
			return true, nil
		})
		if err := run(e, "delete", nightly); err != nil {
			t.Fatal(err)
		}
		if got := e.Stdout.String(); got != "✓ Deleted schedule aaaa1111 for custom: nightly on main\n" {
			t.Errorf("stdout = %q", got)
		}
	})
	t.Run("declined", func(t *testing.T) {
		e := setup(t).TTY()
		stubGet(e)
		e.Prompter.RegisterConfirm("Delete the schedule for custom: nightly on main (0 3 * * *)?", func(string, bool) (bool, error) { return false, nil })
		if err := run(e, "delete", nightly); !errors.Is(err, cmdutil.ErrCancel) {
			t.Errorf("err = %v", err)
		}
	})
}

func TestFindErrors(t *testing.T) {
	unknown := "dddd4444-0000-4000-8000-000000000004"
	tests := []struct {
		name  string
		args  []string
		stubs func(*cmdtest.Env)
		want  string
	}{
		{"no ID", []string{"disable"}, nil, "schedule ID required when not running interactively"},
		{"delete without --yes", []string{"delete", nightly}, nil, "--yes required when not running interactively"},
		{"ambiguous", []string{"disable", "aaaa"}, stubList, "more than one schedule's ID starts with aaaa; give more of it"},
		{"unknown start", []string{"disable", "ffff"}, stubList, "no schedule with ID ffff in acme/widgets"},
		{"empty", []string{"disable", ""}, nil, "no schedule with ID  in acme/widgets"},
		{"unknown ID", []string{"disable", unknown}, func(e *cmdtest.Env) {
			e.HTTP.Register(httpmock.REST("GET", path+"/{"+unknown+"}"), httpmock.StatusStringResponse(400, `{"error":{"message":"Bad request","detail":"Unexpected response body"}}`))
		}, "no schedule with ID " + unknown + " in acme/widgets"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := setup(t)
			if tt.stubs != nil {
				tt.stubs(e)
			}
			if err := run(e, tt.args...); err == nil || err.Error() != tt.want {
				t.Errorf("err = %v, want %s", err, tt.want)
			}
		})
	}
}
