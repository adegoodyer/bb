package org_test

import (
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

const workspaces = `{"values":[
	{"workspace":{"uuid":"{w1}","slug":"acme","name":"Acme Corp"}},
	{"workspace":{"uuid":"{w2}","slug":"side","name":"Side Project"}}
]}`

func setup(t *testing.T) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	t.Setenv("BB_WORKSPACE", "acme")
	e.HTTP.Register(httpmock.REST("GET", "user/workspaces"), httpmock.StringResponse(workspaces))
	return e
}

func TestListTTY(t *testing.T) {
	e := setup(t).TTY()
	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "org list"); err != nil {
		t.Fatal(err)
	}
	want := "\nShowing 2 of 2 workspaces\n\n" +
		"SLUG  NAME          DEFAULT\n" +
		"acme  Acme Corp     ✓\n" +
		"side  Side Project  \n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%q\nwant:\n%q", got, want)
	}
}

func TestListPipedViaWorkspaceAlias(t *testing.T) {
	e := setup(t)
	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "workspace list -L 1"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); got != "acme\tAcme Corp\ttrue\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestListJSON(t *testing.T) {
	e := setup(t)
	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "org list --json slug,isDefault"); err != nil {
		t.Fatal(err)
	}
	want := `[{"isDefault":true,"slug":"acme"},{"isDefault":false,"slug":"side"}]` + "\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout = %s", got)
	}
}
