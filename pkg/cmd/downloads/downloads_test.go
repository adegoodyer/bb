package downloads_test

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

const listPath = "repositories/acme/widgets/downloads"

var created = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

func item(name string, size int64, count int, at time.Time) string {
	return `{"name":"` + name + `","size":` + itoa(size) + `,"downloads":` + itoa(int64(count)) +
		`,"created_on":"` + at.Format(time.RFC3339) + `","user":{"nickname":"monalisa","display_name":"Mona Lisa"},` +
		`"links":{"self":{"href":"https://api.bitbucket.org/2.0/repositories/acme/widgets/downloads/` + name + `"}}}`
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func listJSON(at time.Time) string {
	return `{"values":[` + item("app.zip", 2621440, 14, at) + `,` + item("app.tar.gz", 2097152, 3, at) + `,` + item("notes.txt", 512, 0, at) + `]}`
}

func setup(t *testing.T) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	return e
}

func run(e *cmdtest.Env, args ...string) error {
	return cmdtest.RunArgs(root.NewCmdRoot(e.Factory), append(append([]string{"downloads"}, args...), "-R", "acme/widgets")...)
}

func stubList(e *cmdtest.Env, body string) {
	e.HTTP.Register(httpmock.REST("GET", listPath), httpmock.StringResponse(body))
}

// stubFile serves name through a redirect to a storage host, as Bitbucket does.
func stubFile(e *cmdtest.Env, name, content string) {
	e.HTTP.Register(httpmock.REST("GET", listPath+"/"+name), func(req *http.Request) (*http.Response, error) {
		res, _ := httpmock.StatusStringResponse(302, "")(req)
		res.Header.Set("Location", "https://storage.example.com/"+name+"?sig=1")
		return res, nil
	})
	e.HTTP.Register(func(req *http.Request) bool {
		return req.URL.Host == "storage.example.com" && req.URL.Path == "/"+name
	}, httpmock.StringResponse(content))
}

func TestListPiped(t *testing.T) {
	e := setup(t)
	stubList(e, listJSON(created))
	if err := run(e, "list"); err != nil {
		t.Fatal(err)
	}
	want := "app.zip\t2621440\t14\tmonalisa\t2026-12-01T10:00:00Z\n" +
		"app.tar.gz\t2097152\t3\tmonalisa\t2026-12-01T10:00:00Z\n" +
		"notes.txt\t512\t0\tmonalisa\t2026-12-01T10:00:00Z\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%q\nwant:\n%q", got, want)
	}
}

func TestListTTY(t *testing.T) {
	e := setup(t).TTY()
	stubList(e, listJSON(time.Now().Add(-49*time.Hour)))
	if err := run(e, "list", "-L", "2"); err != nil {
		t.Fatal(err)
	}
	want := "NAME        SIZE      DOWNLOADS  UPLOADED BY  CREATED\n" +
		"app.zip     2.50 MiB  14         monalisa     about 2 days ago\n" +
		"app.tar.gz  2.00 MiB  3          monalisa     about 2 days ago\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
	}
}

func TestListJSON(t *testing.T) {
	e := setup(t)
	stubList(e, listJSON(created))
	if err := run(e, "list", "-L", "1", "--json", "name,size,downloads,uploadedBy,createdAt,url"); err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	if err := json.Unmarshal(e.Stdout.Bytes(), &got); err != nil {
		t.Fatalf("%v: %s", err, e.Stdout.String())
	}
	want := []map[string]any{{
		"name": "app.zip", "size": float64(2621440), "downloads": float64(14), "uploadedBy": "monalisa",
		"createdAt": "2026-12-01T10:00:00Z", "url": "https://api.bitbucket.org/2.0/repositories/acme/widgets/downloads/app.zip",
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("json = %v", got)
	}
}

func TestListEmpty(t *testing.T) {
	e := setup(t)
	stubList(e, `{"values":[]}`)
	err := run(e, "list")
	var noResults cmdutil.NoResultsError
	if !errors.As(err, &noResults) || err.Error() != "no downloads found in acme/widgets" {
		t.Errorf("err = %v", err)
	}
}

type part struct{ field, filename, content string }

// captureUpload records the multipart parts and checks the declared length.
func captureUpload(t *testing.T, parts *[]part) httpmock.Responder {
	return func(req *http.Request) (*http.Response, error) {
		b, err := io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}
		if req.ContentLength != int64(len(b)) {
			t.Errorf("Content-Length %d, body %d bytes", req.ContentLength, len(b))
		}
		_, params, err := mime.ParseMediaType(req.Header.Get("Content-Type"))
		if err != nil {
			return nil, err
		}
		mr := multipart.NewReader(strings.NewReader(string(b)), params["boundary"])
		for {
			p, err := mr.NextPart()
			if err == io.EOF {
				break
			}
			if err != nil {
				return nil, err
			}
			c, _ := io.ReadAll(p)
			*parts = append(*parts, part{p.FormName(), p.FileName(), string(c)})
		}
		return httpmock.StatusStringResponse(201, "")(req)
	}
}

func writeFiles(t *testing.T, files map[string]string) string {
	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestUpload(t *testing.T) {
	e := setup(t).TTY()
	dir := writeFiles(t, map[string]string{"bb_linux.tar.gz": "linux build", "bb_darwin.tar.gz": "darwin build"})
	stubList(e, listJSON(created))
	var parts []part
	e.HTTP.Register(httpmock.REST("POST", listPath), captureUpload(t, &parts))
	if err := run(e, "upload", filepath.Join(dir, "bb_linux.tar.gz"), filepath.Join(dir, "bb_darwin.tar.gz")); err != nil {
		t.Fatal(err)
	}
	want := []part{{"files", "bb_linux.tar.gz", "linux build"}, {"files", "bb_darwin.tar.gz", "darwin build"}}
	if !reflect.DeepEqual(parts, want) {
		t.Errorf("parts = %v", parts)
	}
	if got := e.Stdout.String(); got != "✓ Uploaded 2 files to acme/widgets\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestUploadRefusesExistingName(t *testing.T) {
	e := setup(t)
	dir := writeFiles(t, map[string]string{"app.zip": "new"})
	stubList(e, listJSON(created))
	err := run(e, "upload", filepath.Join(dir, "app.zip"))
	if err == nil || err.Error() != "a download named app.zip already exists in acme/widgets; use --clobber to replace it" {
		t.Errorf("err = %v", err)
	}
}

func TestUploadClobber(t *testing.T) {
	e := setup(t)
	dir := writeFiles(t, map[string]string{"app.zip": "new"})
	var parts []part
	e.HTTP.Register(httpmock.REST("POST", listPath), captureUpload(t, &parts))
	if err := run(e, "upload", filepath.Join(dir, "app.zip"), "--clobber"); err != nil {
		t.Fatal(err)
	}
	if len(parts) != 1 || parts[0].content != "new" {
		t.Errorf("parts = %v", parts)
	}
}

func TestGet(t *testing.T) {
	t.Run("by name, without sending credentials to storage", func(t *testing.T) {
		e := setup(t)
		dir := t.TempDir()
		stubList(e, listJSON(created))
		stubFile(e, "notes.txt", "release notes")
		if err := run(e, "get", "notes.txt", "-D", dir); err != nil {
			t.Fatal(err)
		}
		if b, _ := os.ReadFile(filepath.Join(dir, "notes.txt")); string(b) != "release notes" {
			t.Errorf("file = %q", b)
		}
		for _, r := range e.HTTP.Requests {
			if r.URL.Host == "storage.example.com" && r.Header.Get("Authorization") != "" {
				t.Error("credentials sent to the storage host")
			}
		}
	})
	t.Run("by pattern", func(t *testing.T) {
		e := setup(t)
		dir := t.TempDir()
		stubList(e, listJSON(created))
		stubFile(e, "app.zip", "zip")
		stubFile(e, "app.tar.gz", "tgz")
		if err := run(e, "get", "-p", "*.zip", "-p", "*.gz", "-D", dir); err != nil {
			t.Fatal(err)
		}
		entries, _ := os.ReadDir(dir)
		var names []string
		for _, en := range entries {
			names = append(names, en.Name())
		}
		if want := []string{"app.tar.gz", "app.zip"}; !reflect.DeepEqual(names, want) {
			t.Errorf("files = %v", names)
		}
	})
	t.Run("to stdout", func(t *testing.T) {
		e := setup(t)
		stubList(e, listJSON(created))
		stubFile(e, "notes.txt", "release notes")
		if err := run(e, "get", "notes.txt", "-O", "-"); err != nil {
			t.Fatal(err)
		}
		if e.Stdout.String() != "release notes" {
			t.Errorf("stdout = %q", e.Stdout.String())
		}
	})
	t.Run("picker", func(t *testing.T) {
		e := setup(t).TTY()
		dir := t.TempDir()
		stubList(e, listJSON(created))
		stubFile(e, "app.zip", "zip")
		e.Prompter.RegisterMultiSelect("Select downloads", nil, []string{"app.zip", "app.tar.gz", "notes.txt"},
			func(_ string, _, _ []string) ([]int, error) { return []int{0}, nil })
		if err := run(e, "get", "-D", dir); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(dir, "app.zip")); err != nil {
			t.Error(err)
		}
	})
}

func TestGetExistingFile(t *testing.T) {
	setupExisting := func(t *testing.T) (*cmdtest.Env, string) {
		e := setup(t)
		dir := writeFiles(t, map[string]string{"notes.txt": "old"})
		stubList(e, listJSON(created))
		return e, dir
	}
	t.Run("refuses", func(t *testing.T) {
		e, dir := setupExisting(t)
		err := run(e, "get", "notes.txt", "-D", dir)
		if err == nil || !strings.Contains(err.Error(), "notes.txt already exists (use --clobber to overwrite or --skip-existing to skip)") {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("skip", func(t *testing.T) {
		e, dir := setupExisting(t)
		if err := run(e, "get", "notes.txt", "-D", dir, "--skip-existing"); err != nil {
			t.Fatal(err)
		}
		if b, _ := os.ReadFile(filepath.Join(dir, "notes.txt")); string(b) != "old" {
			t.Errorf("file = %q", b)
		}
	})
	t.Run("clobber", func(t *testing.T) {
		e, dir := setupExisting(t)
		stubFile(e, "notes.txt", "new")
		if err := run(e, "get", "notes.txt", "-D", dir, "--clobber"); err != nil {
			t.Fatal(err)
		}
		if b, _ := os.ReadFile(filepath.Join(dir, "notes.txt")); string(b) != "new" {
			t.Errorf("file = %q", b)
		}
	})
}

func TestGetErrors(t *testing.T) {
	for _, tt := range []struct {
		name string
		args []string
		want string
	}{
		{"unknown name", []string{"get", "missing.zip"}, "no download named missing.zip in acme/widgets"},
		{"no pattern match", []string{"get", "-p", "*.exe"}, "no downloads match the given patterns"},
		{"output with several files", []string{"get", "-p", "app.*", "-O", "out"}, "can't write more than one download with --output; got 2"},
		{"nothing chosen when piped", []string{"get"}, "specify download names or --pattern when not running interactively"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			e := setup(t)
			if len(tt.args) > 1 {
				stubList(e, listJSON(created))
			}
			err := run(e, tt.args...)
			if err == nil || err.Error() != tt.want {
				t.Errorf("err = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestDelete(t *testing.T) {
	t.Run("confirms one", func(t *testing.T) {
		e := setup(t).TTY()
		e.Prompter.RegisterConfirm("Delete app.zip from acme/widgets?", func(_ string, _ bool) (bool, error) { return true, nil })
		e.HTTP.Register(httpmock.REST("DELETE", listPath+"/app.zip"), httpmock.StatusStringResponse(204, ""))
		if err := run(e, "delete", "app.zip"); err != nil {
			t.Fatal(err)
		}
		if got := e.Stdout.String(); got != "✓ Deleted app.zip from acme/widgets\n" {
			t.Errorf("stdout = %q", got)
		}
	})
	t.Run("confirms several", func(t *testing.T) {
		e := setup(t).TTY()
		e.Prompter.RegisterConfirm("Delete 2 downloads from acme/widgets?", func(_ string, _ bool) (bool, error) { return true, nil })
		e.HTTP.Register(httpmock.REST("DELETE", listPath+"/app.zip"), httpmock.StatusStringResponse(204, ""))
		e.HTTP.Register(httpmock.REST("DELETE", listPath+"/notes.txt"), httpmock.StatusStringResponse(204, ""))
		if err := run(e, "delete", "app.zip", "notes.txt"); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("declined", func(t *testing.T) {
		e := setup(t).TTY()
		e.Prompter.RegisterConfirm("Delete app.zip from acme/widgets?", func(_ string, _ bool) (bool, error) { return false, nil })
		if err := run(e, "delete", "app.zip"); !errors.Is(err, cmdutil.ErrCancel) {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("piped needs --yes", func(t *testing.T) {
		e := setup(t)
		if err := run(e, "delete", "app.zip"); err == nil || err.Error() != "--yes required when not running interactively" {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("escapes names", func(t *testing.T) {
		e := setup(t)
		e.HTTP.Register(func(req *http.Request) bool {
			return req.Method == "DELETE" && req.URL.EscapedPath() == "/2.0/"+listPath+"/my%20app%231.zip"
		}, httpmock.StatusStringResponse(204, ""))
		if err := run(e, "delete", "my app#1.zip", "--yes"); err != nil {
			t.Fatal(err)
		}
	})
}

// Bitbucket answers 402 when the workspace's plan doesn't include a feature.
func TestPlanRestriction(t *testing.T) {
	e := setup(t)
	e.HTTP.Register(httpmock.REST("GET", listPath), httpmock.StatusStringResponse(402, ""))
	err := run(e, "list")
	want := "HTTP 402: this isn't available on the workspace's Bitbucket plan (https://api.bitbucket.org/2.0/repositories/acme/widgets/downloads?pagelen=100)"
	if err == nil || err.Error() != want {
		t.Errorf("err = %v\nwant %s", err, want)
	}
}
