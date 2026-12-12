package diff_test

import (
	"strings"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

const rawDiff = `diff --git a/main.go b/main.go
index 1111111..2222222 100644
--- a/main.go
+++ b/main.go
@@ -1,3 +1,3 @@
 package main
-removed line
+added line
diff --git a/go.sum b/go.sum
index 3333333..4444444 100644
--- a/go.sum
+++ b/go.sum
@@ -1 +1 @@
-old sum
+new sum
`

func setup(t *testing.T) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pullrequests/12"), httpmock.StringResponse(
		`{"id":12,"links":{"html":{"href":"https://bitbucket.org/acme/widgets/pull-requests/12"}}}`))
	return e
}

func stubDiff(e *cmdtest.Env, kind, body string) {
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pullrequests/12/"+kind), httpmock.StringResponse(body))
}

func run(e *cmdtest.Env, args string) error {
	return cmdtest.Run(root.NewCmdRoot(e.Factory), "pr diff 12 -R acme/widgets "+args)
}

func TestDiffPipedIsRaw(t *testing.T) {
	e := setup(t)
	stubDiff(e, "diff", rawDiff)
	if err := run(e, ""); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); got != rawDiff {
		t.Errorf("stdout:\n%s", got)
	}
}

func TestDiffColor(t *testing.T) {
	tests := []struct {
		name, args string
		tty, color bool
	}{
		{"auto in a terminal", "", true, true},
		{"never in a terminal", "--color never", true, false},
		{"always when piped", "--color always", false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := setup(t)
			if tt.tty {
				e.TTY()
				e.IO.SetColorEnabled(true)
			}
			stubDiff(e, "diff", rawDiff)
			if err := run(e, tt.args); err != nil {
				t.Fatal(err)
			}
			got := e.Stdout.String()
			colored := strings.Contains(got, "\x1b[0;32m+added line\x1b[0m") &&
				strings.Contains(got, "\x1b[0;31m-removed line\x1b[0m") &&
				strings.Contains(got, "\x1b[0;36m@@ -1,3 +1,3 @@\x1b[0m") &&
				strings.Contains(got, "\x1b[1mdiff --git a/main.go b/main.go\x1b[0m")
			if colored != tt.color {
				t.Errorf("colored = %v, want %v:\n%q", colored, tt.color, got)
			}
			if !tt.color && got != rawDiff {
				t.Errorf("uncolored output changed:\n%q", got)
			}
		})
	}
}

func TestDiffNameOnly(t *testing.T) {
	e := setup(t)
	stubDiff(e, "diffstat", `{"values":[{"new":{"path":"main.go"}},{"old":{"path":"gone.go"},"new":null}]}`)
	if err := run(e, "--name-only"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); got != "main.go\ngone.go\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestDiffPatch(t *testing.T) {
	e := setup(t)
	stubDiff(e, "patch", "From abc Mon Sep 17 00:00:00 2001\n")
	if err := run(e, "--patch"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); got != "From abc Mon Sep 17 00:00:00 2001\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestDiffExclude(t *testing.T) {
	e := setup(t)
	stubDiff(e, "diff", rawDiff)
	if err := run(e, "--exclude *.sum"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); strings.Contains(got, "go.sum") || !strings.Contains(got, "+added line") {
		t.Errorf("stdout:\n%s", got)
	}
}

func TestDiffWeb(t *testing.T) {
	e := setup(t)
	if err := run(e, "--web"); err != nil {
		t.Fatal(err)
	}
	if want := "https://bitbucket.org/acme/widgets/pull-requests/12/diff"; len(e.Browser.URLs) != 1 || e.Browser.URLs[0] != want {
		t.Errorf("opened %v", e.Browser.URLs)
	}
}

func TestDiffBadColor(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	err := run(e, "--color sometimes")
	if want := "the value for `--color` must be one of \"auto\", \"always\", or \"never\""; err == nil || err.Error() != want {
		t.Errorf("err = %v", err)
	}
}
