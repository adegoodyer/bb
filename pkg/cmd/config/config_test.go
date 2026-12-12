package config_test

import (
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
)

func run(e *cmdtest.Env, args ...string) error {
	return cmdtest.RunArgs(root.NewCmdRoot(e.Factory), append([]string{"config"}, args...)...)
}

func TestSetThenGet(t *testing.T) {
	e := cmdtest.New(t)
	if err := run(e, "set", "git_protocol", "ssh"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); got != "" {
		t.Errorf("set printed %q", got)
	}
	if err := run(e, "get", "git_protocol"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); got != "ssh\n" {
		t.Errorf("get = %q", got)
	}
}

func TestGetDefaultAndUnset(t *testing.T) {
	e := cmdtest.New(t)
	if err := run(e, "get", "prompt"); err != nil {
		t.Fatal(err)
	}
	if err := run(e, "get", "editor"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); got != "enabled\n" {
		t.Errorf("stdout = %q (unset keys print nothing)", got)
	}
}

func TestList(t *testing.T) {
	e := cmdtest.New(t)
	if err := run(e, "set", "editor", "vim"); err != nil {
		t.Fatal(err)
	}
	if err := run(e, "list"); err != nil {
		t.Fatal(err)
	}
	want := "git_protocol=https\neditor=vim\nprompt=enabled\npager=\nbrowser=\ndefault_workspace=\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
	}
}

func TestErrors(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"set", "git_protocol", "ftp"}, `failed to set "git_protocol" to "ftp": valid values are 'https', 'ssh'`},
		{[]string{"set", "colour", "red"}, `unknown config key "colour"; known keys: git_protocol, editor, prompt, pager, browser, default_workspace`},
		{[]string{"get", "colour"}, `unknown config key "colour"; known keys: git_protocol, editor, prompt, pager, browser, default_workspace`},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			e := cmdtest.New(t)
			err := run(e, tt.args...)
			if err == nil || err.Error() != tt.want {
				t.Errorf("err = %v", err)
			}
		})
	}
}

func TestWorksWithoutLogin(t *testing.T) {
	e := cmdtest.New(t)
	if err := run(e, "list"); err != nil {
		t.Fatalf("config should not need auth: %v", err)
	}
}
