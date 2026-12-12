package gpgkey_test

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

const keyPath = "users/{me}/gpg-keys"

func keys(added time.Time) string {
	return `{"values":[
		{"key_id":"3AA5C34371567BD2","fingerprint":"ABCD00003AA5C34371567BD2","name":"Mona Lisa <mona@example.com>",
		 "added_on":"` + added.Format(time.RFC3339) + `","expires_on":"2027-06-01T00:00:00Z","last_used":"` + added.Format(time.RFC3339) + `"},
		{"key_id":"1111222233334444","fingerprint":"FFFF1111222233334444","name":"Work key","added_on":"` + added.Format(time.RFC3339) + `"}
	]}`
}

var added = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

func setup(t *testing.T) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StringResponse(`{"uuid":"{me}"}`))
	return e
}

func run(e *cmdtest.Env, args ...string) error {
	return cmdtest.RunArgs(root.NewCmdRoot(e.Factory), append([]string{"gpg-key"}, args...)...)
}

func TestListPiped(t *testing.T) {
	e := setup(t)
	e.HTTP.Register(httpmock.REST("GET", keyPath), httpmock.StringResponse(keys(added)))
	if err := run(e, "list"); err != nil {
		t.Fatal(err)
	}
	want := "Mona Lisa <mona@example.com>\t3AA5C34371567BD2\t2026-12-01T10:00:00Z\t2027-06-01T00:00:00Z\t2026-12-01T10:00:00Z\n" +
		"Work key\t1111222233334444\t2026-12-01T10:00:00Z\t\t\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%q\nwant:\n%q", got, want)
	}
}

func TestListTTY(t *testing.T) {
	e := setup(t).TTY()
	e.IO.SetTerminalWidth(120)
	ago := time.Now().Add(-49 * time.Hour)
	e.HTTP.Register(httpmock.REST("GET", keyPath), httpmock.StringResponse(keys(ago)))
	if err := run(e, "list"); err != nil {
		t.Fatal(err)
	}
	want := "NAME                          KEY ID            ADDED             EXPIRES     LAST USED\n" +
		"Mona Lisa <mona@example.com>  3AA5C34371567BD2  about 2 days ago  2027-06-01  about 2 days ago\n" +
		"Work key                      1111222233334444  about 2 days ago  Never       never\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
	}
}

func TestAdd(t *testing.T) {
	e := setup(t).TTY()
	armored := "-----BEGIN PGP PUBLIC KEY BLOCK-----\nmQENBF\n-----END PGP PUBLIC KEY BLOCK-----\n"
	path := filepath.Join(t.TempDir(), "key.asc")
	if err := os.WriteFile(path, []byte(armored), 0o644); err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	e.HTTP.Register(httpmock.REST("POST", keyPath), prtest.Capture(&body, `{"key_id":"X"}`))
	if err := run(e, "add", path); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(body, map[string]any{"key": armored}) {
		t.Errorf("POST body = %v", body)
	}
	if got := e.Stderr.String(); got != "✓ GPG key added to your account\n" {
		t.Errorf("stderr = %q", got)
	}
}

func TestDelete(t *testing.T) {
	for _, arg := range []string{"3aa5c34371567bd2", "ABCD00003AA5C34371567BD2"} {
		t.Run(arg, func(t *testing.T) {
			e := setup(t).TTY()
			e.HTTP.Register(httpmock.REST("GET", keyPath), httpmock.StringResponse(keys(added)))
			e.Prompter.RegisterInput("Type 3AA5C34371567BD2 to confirm deletion:", func(_, _ string) (string, error) { return "3AA5C34371567BD2", nil })
			e.HTTP.Register(httpmock.REST("DELETE", keyPath+"/ABCD00003AA5C34371567BD2"), httpmock.StatusStringResponse(204, ""))
			if err := run(e, "delete", arg); err != nil {
				t.Fatal(err)
			}
			if got := e.Stderr.String(); got != "✓ GPG key 3AA5C34371567BD2 deleted from your account\n" {
				t.Errorf("stderr = %q", got)
			}
		})
	}
	t.Run("unknown", func(t *testing.T) {
		e := setup(t)
		e.HTTP.Register(httpmock.REST("GET", keyPath), httpmock.StringResponse(keys(added)))
		if err := run(e, "delete", "DEAD", "--yes"); err == nil || err.Error() != "no GPG key matching DEAD" {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("needs --yes when piped", func(t *testing.T) {
		e := cmdtest.New(t)
		e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
		if err := run(e, "delete", "X"); err == nil || err.Error() != "--yes required when not running interactively" {
			t.Errorf("err = %v", err)
		}
	})
}
