package sshkey_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/adegoodyer/bb/pkg/cmd/pr/prtest"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

const keyPath = "users/{me}/ssh-keys"

func keys(created time.Time) string {
	return `{"values":[
		{"uuid":"{k1}","label":"laptop","key":"ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl","created_on":"` + created.Format(time.RFC3339) + `","last_used":"` + created.Add(time.Hour).Format(time.RFC3339) + `"},
		{"uuid":"{k2}","label":"ci","key":"ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABgQC7","created_on":"` + created.Format(time.RFC3339) + `"}
	]}`
}

var created = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

func setup(t *testing.T) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StringResponse(`{"uuid":"{me}"}`))
	return e
}

func run(e *cmdtest.Env, args ...string) error {
	return cmdtest.RunArgs(root.NewCmdRoot(e.Factory), append([]string{"ssh-key"}, args...)...)
}

func TestListPiped(t *testing.T) {
	e := setup(t)
	e.HTTP.Register(httpmock.REST("GET", keyPath), httpmock.StringResponse(keys(created)))
	if err := run(e, "list"); err != nil {
		t.Fatal(err)
	}
	want := "laptop\tk1\tssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl\t2026-12-01T10:00:00Z\t2026-12-01T11:00:00Z\n" +
		"ci\tk2\tssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABgQC7\t2026-12-01T10:00:00Z\t\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%q\nwant:\n%q", got, want)
	}
}

func TestListTTY(t *testing.T) {
	e := setup(t).TTY()
	ago := time.Now().Add(-49 * time.Hour)
	e.HTTP.Register(httpmock.REST("GET", keyPath), httpmock.StringResponse(keys(ago)))
	if err := run(e, "list"); err != nil {
		t.Fatal(err)
	}
	want := "TITLE   ID  KEY                            ADDED             LAST USED\n" +
		"laptop  k1  ssh-ed25519 AAAAC3NzaC…l9GKJl  about 2 days ago  about 2 days ago\n" +
		"ci      k2  ssh-rsa AAAAB3NzaC…ABgQC7      about 2 days ago  never\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
	}
}

func TestAdd(t *testing.T) {
	tests := []struct {
		name  string
		args  []string
		stdin string
		want  map[string]any
	}{
		{"file, title from comment", []string{"add", "KEYFILE"}, "", map[string]any{"key": "ssh-ed25519 AAAAkey mona@laptop", "label": "mona@laptop"}},
		{"stdin with title", []string{"add", "-", "-t", "Work laptop"}, "ssh-ed25519 AAAAkey mona@laptop\n", map[string]any{"key": "ssh-ed25519 AAAAkey mona@laptop", "label": "Work laptop"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := setup(t).TTY()
			path := filepath.Join(t.TempDir(), "id.pub")
			if err := os.WriteFile(path, []byte("ssh-ed25519 AAAAkey mona@laptop\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			args := append([]string{}, tt.args...)
			for i, a := range args {
				if a == "KEYFILE" {
					args[i] = path
				}
			}
			e.Stdin.WriteString(tt.stdin)
			var body map[string]any
			e.HTTP.Register(httpmock.REST("POST", keyPath), prtest.Capture(&body, `{"uuid":"{k3}"}`))
			if err := run(e, args...); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(body, tt.want) {
				t.Errorf("POST body = %v", body)
			}
			if got := e.Stderr.String(); got != "✓ Public key added to your account\n" {
				t.Errorf("stderr = %q", got)
			}
		})
	}
}

func TestAddSigningNotSupported(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	err := run(e, "add", "-", "--type", "signing")
	if want := "Bitbucket SSH keys are for authentication only; `--type signing` is not supported"; err == nil || err.Error() != want {
		t.Errorf("err = %v", err)
	}
}

func TestDelete(t *testing.T) {
	t.Run("confirm by typing title", func(t *testing.T) {
		e := setup(t).TTY()
		e.HTTP.Register(httpmock.REST("GET", keyPath), httpmock.StringResponse(keys(created)))
		e.Prompter.RegisterInput("Type laptop to confirm deletion:", func(_, _ string) (string, error) { return "laptop", nil })
		e.HTTP.Register(httpmock.REST("DELETE", keyPath+"/{k1}"), httpmock.StatusStringResponse(204, ""))
		if err := run(e, "delete", "k1"); err != nil {
			t.Fatal(err)
		}
		if got := e.Stderr.String(); got != "✓ SSH key \"laptop\" (k1) deleted from your account\n" {
			t.Errorf("stderr = %q", got)
		}
	})
	t.Run("wrong title", func(t *testing.T) {
		e := setup(t).TTY()
		e.HTTP.Register(httpmock.REST("GET", keyPath), httpmock.StringResponse(keys(created)))
		e.Prompter.RegisterInput("Type laptop to confirm deletion:", func(_, _ string) (string, error) { return "nope", nil })
		if err := run(e, "delete", "k1"); err == nil || err.Error() != "confirmation did not match key title" {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("needs --yes when piped", func(t *testing.T) {
		e := cmdtest.New(t)
		e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
		if err := run(e, "delete", "k1"); err == nil || err.Error() != "--yes required when not running interactively" {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("unknown key", func(t *testing.T) {
		e := setup(t)
		e.HTTP.Register(httpmock.REST("GET", keyPath), httpmock.StringResponse(keys(created)))
		if err := run(e, "delete", "k9", "--yes"); err == nil || err.Error() != "no SSH key with ID k9" {
			t.Errorf("err = %v", err)
		}
	})
}
