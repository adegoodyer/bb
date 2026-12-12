package deploykey_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/adegoodyer/bb/pkg/cmd/pr/prtest"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

const keysPath = "repositories/acme/widgets/deploy-keys"

var added = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

func keysJSON(at time.Time) string {
	return `{"values":[
		{"id":7,"label":"ci","key":"ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl","added_on":"` + at.Format(time.RFC3339) + `","last_used":"` + at.Add(time.Hour).Format(time.RFC3339) + `"},
		{"id":9,"label":"backup","key":"ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABgQC7","added_on":"` + at.Format(time.RFC3339) + `","last_used":null}
	]}`
}

func setup(t *testing.T) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	return e
}

func run(e *cmdtest.Env, args ...string) error {
	return cmdtest.RunArgs(root.NewCmdRoot(e.Factory), append([]string{"repo", "deploy-key"}, args...)...)
}

func TestListPiped(t *testing.T) {
	e := setup(t)
	e.HTTP.Register(httpmock.REST("GET", keysPath), httpmock.StringResponse(keysJSON(added)))
	if err := run(e, "list", "-R", "acme/widgets"); err != nil {
		t.Fatal(err)
	}
	want := "7\tci\tread-only\tssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl\t2026-12-01T10:00:00Z\t2026-12-01T11:00:00Z\n" +
		"9\tbackup\tread-only\tssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABgQC7\t2026-12-01T10:00:00Z\t\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%q\nwant:\n%q", got, want)
	}
}

func TestListTTY(t *testing.T) {
	e := setup(t).TTY()
	e.IO.SetTerminalWidth(120)
	e.HTTP.Register(httpmock.REST("GET", keysPath), httpmock.StringResponse(keysJSON(time.Now().Add(-49*time.Hour))))
	if err := run(e, "list", "-R", "acme/widgets"); err != nil {
		t.Fatal(err)
	}
	want := "ID  TITLE   TYPE       KEY                            CREATED AT        LAST USED\n" +
		"7   ci      read-only  ssh-ed25519 AAAAC3NzaC…l9GKJl  about 2 days ago  about 2 days ago\n" +
		"9   backup  read-only  ssh-rsa AAAAB3NzaC…ABgQC7      about 2 days ago  never\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
	}
}

func TestListJSON(t *testing.T) {
	e := setup(t)
	e.HTTP.Register(httpmock.REST("GET", keysPath), httpmock.StringResponse(keysJSON(added)))
	if err := run(e, "list", "-R", "acme/widgets", "--json", "id,title,readOnly,createdAt,lastUsed"); err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	if err := json.Unmarshal(e.Stdout.Bytes(), &got); err != nil {
		t.Fatalf("%v: %s", err, e.Stdout.String())
	}
	want := []map[string]any{
		{"id": float64(7), "title": "ci", "readOnly": true, "createdAt": "2026-12-01T10:00:00Z", "lastUsed": "2026-12-01T11:00:00Z"},
		{"id": float64(9), "title": "backup", "readOnly": true, "createdAt": "2026-12-01T10:00:00Z", "lastUsed": nil},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("json = %v", got)
	}
}

func TestListEmpty(t *testing.T) {
	e := setup(t)
	e.HTTP.Register(httpmock.REST("GET", keysPath), httpmock.StringResponse(`{"values":[]}`))
	err := run(e, "list", "-R", "acme/widgets")
	var noResults cmdutil.NoResultsError
	if err == nil || err.Error() != "no deploy keys found in acme/widgets" || !errorsAs(err, &noResults) {
		t.Errorf("err = %v", err)
	}
}

func TestAdd(t *testing.T) {
	e := setup(t).TTY()
	keyFile := filepath.Join(t.TempDir(), "id.pub")
	if err := os.WriteFile(keyFile, []byte("ssh-ed25519 AAAAC3Nz deploy@ci\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	e.HTTP.Register(httpmock.REST("POST", keysPath), prtest.Capture(&body, `{"id":11}`))
	if err := run(e, "add", keyFile, "-R", "acme/widgets"); err != nil {
		t.Fatal(err)
	}
	if want := map[string]any{"key": "ssh-ed25519 AAAAC3Nz deploy@ci", "label": "deploy@ci"}; !reflect.DeepEqual(body, want) {
		t.Errorf("POST body = %v", body)
	}
	if got := e.Stdout.String(); got != "✓ Deploy key added to acme/widgets\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestAddFromStdinWithTitle(t *testing.T) {
	e := setup(t)
	e.Stdin.WriteString("ssh-ed25519 AAAAC3Nz\n")
	var body map[string]any
	e.HTTP.Register(httpmock.REST("POST", keysPath), prtest.Capture(&body, `{"id":11}`))
	if err := run(e, "add", "-", "-t", "Release bot", "-R", "acme/widgets"); err != nil {
		t.Fatal(err)
	}
	if want := map[string]any{"key": "ssh-ed25519 AAAAC3Nz", "label": "Release bot"}; !reflect.DeepEqual(body, want) {
		t.Errorf("POST body = %v", body)
	}
	if e.Stdout.String() != "" {
		t.Errorf("piped stdout = %q", e.Stdout.String())
	}
}

func TestAddAllowWrite(t *testing.T) {
	e := setup(t)
	err := run(e, "add", "-", "--allow-write", "-R", "acme/widgets")
	if err == nil || !strings.Contains(err.Error(), "Bitbucket deploy keys are read-only") {
		t.Errorf("err = %v", err)
	}
}

func TestDelete(t *testing.T) {
	e := setup(t).TTY()
	e.HTTP.Register(httpmock.REST("DELETE", keysPath+"/7"), httpmock.StatusStringResponse(204, ""))
	if err := run(e, "delete", "7", "-R", "acme/widgets"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); got != "✓ Deploy key deleted from acme/widgets\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestDeleteRejectsNonNumericID(t *testing.T) {
	e := setup(t)
	err := run(e, "delete", "ci", "-R", "acme/widgets")
	if err == nil || err.Error() != `invalid deploy key ID "ci"; see bb repo deploy-key list` {
		t.Errorf("err = %v", err)
	}
}

func errorsAs(err error, target *cmdutil.NoResultsError) bool {
	return errors.As(err, target)
}
