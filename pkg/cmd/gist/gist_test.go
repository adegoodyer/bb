package gist_test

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
	"strings"
	"testing"
	"time"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

func snippet(id, title string, private bool, updated time.Time, files ...string) map[string]any {
	fs := map[string]any{}
	for _, f := range files {
		fs[f] = map[string]any{}
	}
	return map[string]any{
		"id": id, "title": title, "is_private": private, "updated_on": updated.Format(time.RFC3339),
		"files": fs,
		"links": map[string]any{
			"html":  map[string]any{"href": "https://bitbucket.org/acme/workspace/snippets/" + id + "/" + strings.ToLower(title)},
			"clone": []any{map[string]any{"name": "https", "href": "https://bitbucket.org/snippets/acme/" + id + ".git"}},
		},
	}
}

func js(v any) string { b, _ := json.Marshal(v); return string(b) }

var updated = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

func setup(t *testing.T) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	t.Setenv("BB_WORKSPACE", "acme")
	return e
}

func run(e *cmdtest.Env, args ...string) error {
	return cmdtest.RunArgs(root.NewCmdRoot(e.Factory), append([]string{"gist"}, args...)...)
}

func stubList(e *cmdtest.Env, snippets ...map[string]any) {
	// Bitbucket leaves files out of lists unless asked for them.
	e.HTTP.Register(httpmock.QueryMatcher("GET", "snippets/acme", map[string]string{"fields": "+values.files.*"}),
		httpmock.StringResponse(js(map[string]any{"values": snippets})))
}

func TestListPiped(t *testing.T) {
	e := setup(t)
	stubList(e, snippet("kypj", "Deploy notes", true, updated, "notes.md"), snippet("abcd", "Script", false, updated, "a.sh", "b.sh"))
	if err := run(e, "list"); err != nil {
		t.Fatal(err)
	}
	want := "kypj\tDeploy notes\t1 file\tsecret\t2026-12-01T10:00:00Z\n" +
		"abcd\tScript\t2 files\tpublic\t2026-12-01T10:00:00Z\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%q\nwant:\n%q", got, want)
	}
}

func TestListTTYAndFilters(t *testing.T) {
	e := setup(t).TTY()
	ago := time.Now().Add(-49 * time.Hour)
	stubList(e, snippet("kypj", "Deploy notes", true, ago, "notes.md"), snippet("abcd", "Script", false, ago, "a.sh", "b.sh"))
	if err := run(e, "list", "--secret"); err != nil {
		t.Fatal(err)
	}
	want := "ID    DESCRIPTION   FILES   VISIBILITY  UPDATED\n" +
		"kypj  Deploy notes  1 file  secret      about 2 days ago\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
	}
}

func TestListFilterRegex(t *testing.T) {
	e := setup(t)
	stubList(e, snippet("kypj", "Deploy notes", true, updated, "notes.md"), snippet("abcd", "Script", false, updated, "a.sh"))
	if err := run(e, "list", "--filter", `\.sh$`); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); !strings.HasPrefix(got, "abcd\t") || strings.Contains(got, "kypj") {
		t.Errorf("stdout = %q", got)
	}
}

func TestListNone(t *testing.T) {
	e := setup(t)
	stubList(e)
	err := run(e, "list")
	var noResults cmdutil.NoResultsError
	if !errors.As(err, &noResults) || err.Error() != "no gists found" {
		t.Errorf("err = %v", err)
	}
}

func stubSnippet(e *cmdtest.Env, s map[string]any, contents map[string]string) {
	e.HTTP.Register(httpmock.REST("GET", "snippets/acme/"+s["id"].(string)), httpmock.StringResponse(js(s)))
	for name, content := range contents {
		e.HTTP.Register(httpmock.REST("GET", "snippets/acme/"+s["id"].(string)+"/files/"+name), httpmock.StringResponse(content))
	}
}

func TestViewPiped(t *testing.T) {
	e := setup(t)
	stubSnippet(e, snippet("abcd", "Script", false, updated, "a.sh", "b.sh"), map[string]string{"a.sh": "echo a\n", "b.sh": "echo b\n"})
	if err := run(e, "view", "abcd"); err != nil {
		t.Fatal(err)
	}
	want := "a.sh\n\necho a\n\nb.sh\n\necho b\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%q\nwant:\n%q", got, want)
	}
}

func TestViewTTY(t *testing.T) {
	e := setup(t).TTY()
	stubSnippet(e, snippet("kypj", "Deploy notes", true, updated, "notes.md"), map[string]string{"notes.md": "# Steps\n\nRun it.\n"})
	if err := run(e, "view", "https://bitbucket.org/acme/workspace/snippets/kypj/deploy-notes"); err != nil {
		t.Fatal(err)
	}
	out := e.Stdout.String()
	if !strings.HasPrefix(out, "Deploy notes\n\nnotes.md\n\n") || !strings.Contains(out, "  Run it.") {
		t.Errorf("stdout:\n%s", out)
	}
}

func TestViewOptions(t *testing.T) {
	t.Run("--filename", func(t *testing.T) {
		e := setup(t)
		stubSnippet(e, snippet("abcd", "Script", false, updated, "a.sh", "b.sh"), map[string]string{"b.sh": "echo b\n"})
		if err := run(e, "view", "abcd", "-f", "b.sh"); err != nil {
			t.Fatal(err)
		}
		if got := e.Stdout.String(); got != "echo b\n" {
			t.Errorf("stdout = %q", got)
		}
	})
	t.Run("--files", func(t *testing.T) {
		e := setup(t)
		stubSnippet(e, snippet("abcd", "Script", false, updated, "b.sh", "a.sh"), nil)
		if err := run(e, "view", "abcd", "--files"); err != nil {
			t.Fatal(err)
		}
		if got := e.Stdout.String(); got != "a.sh\nb.sh\n" {
			t.Errorf("stdout = %q", got)
		}
	})
	t.Run("--web", func(t *testing.T) {
		e := setup(t)
		stubSnippet(e, snippet("abcd", "Script", false, updated, "a.sh"), nil)
		if err := run(e, "view", "abcd", "--web"); err != nil {
			t.Fatal(err)
		}
		if len(e.Browser.URLs) != 1 || e.Browser.URLs[0] != "https://bitbucket.org/acme/workspace/snippets/abcd/script" {
			t.Errorf("opened %v", e.Browser.URLs)
		}
	})
}

func TestViewPromptsForSnippet(t *testing.T) {
	e := setup(t).TTY()
	stubList(e, snippet("kypj", "Deploy notes", true, updated, "notes.md"), snippet("abcd", "Script", false, updated, "a.sh"))
	e.Prompter.RegisterSelect("Select a gist", []string{"Deploy notes (kypj)", "Script (abcd)"}, func(_, _ string, _ []string) (int, error) { return 1, nil })
	stubSnippet(e, snippet("abcd", "Script", false, updated, "a.sh"), map[string]string{"a.sh": "echo a\n"})
	if err := run(e, "view"); err != nil {
		t.Fatal(err)
	}
}

// --- helpers used by later slices ---

// formOf parses a multipart/form-data request into fields and files.
func formOf(t *testing.T, req *http.Request) (map[string][]string, map[string]string) {
	t.Helper()
	_, params, err := mime.ParseMediaType(req.Header.Get("Content-Type"))
	if err != nil {
		t.Fatal(err)
	}
	r := multipart.NewReader(req.Body, params["boundary"])
	fields, files := map[string][]string{}, map[string]string{}
	for {
		p, err := r.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(p)
		if p.FileName() != "" {
			files[p.FileName()] = string(b)
		} else {
			fields[p.FormName()] = append(fields[p.FormName()], string(b))
		}
	}
	return fields, files
}

func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	return dir
}

// stubCreate captures the multipart POST to snippets/<ws>.
func stubCreate(t *testing.T, e *cmdtest.Env, ws string, fields *map[string][]string, files *map[string]string) {
	e.HTTP.Register(httpmock.REST("POST", "snippets/"+ws), func(req *http.Request) (*http.Response, error) {
		*fields, *files = formOf(t, req)
		return httpmock.StringResponse(js(snippet("new1", "x", true, updated, "a.sh")))(req)
	})
}

func TestCreateFiles(t *testing.T) {
	e := setup(t).TTY()
	writeFiles(t, map[string]string{"a.sh": "echo a\n", "b.sh": "echo b\n"})
	var fields map[string][]string
	var files map[string]string
	stubCreate(t, e, "acme", &fields, &files)

	if err := run(e, "create", "a.sh", "b.sh", "-d", "Scripts"); err != nil {
		t.Fatal(err)
	}
	wantFields := map[string][]string{"title": {"Scripts"}, "is_private": {"true"}, "scm": {"git"}}
	if !reflect.DeepEqual(fields, wantFields) {
		t.Errorf("fields = %v", fields)
	}
	if !reflect.DeepEqual(files, map[string]string{"a.sh": "echo a\n", "b.sh": "echo b\n"}) {
		t.Errorf("files = %v", files)
	}
	if got := e.Stderr.String(); got != "- Creating gist with 2 files\n✓ Created secret gist\n" {
		t.Errorf("stderr = %q", got)
	}
	if got := e.Stdout.String(); got != "https://bitbucket.org/acme/workspace/snippets/new1/x\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestCreateFromStdin(t *testing.T) {
	tests := []struct {
		args []string
		name string
	}{
		{[]string{"create", "-f", "notes.txt"}, "notes.txt"},
		{[]string{"create", "-"}, "gistfile0.txt"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := setup(t)
			e.Stdin.WriteString("from stdin\n")
			var fields map[string][]string
			var files map[string]string
			stubCreate(t, e, "acme", &fields, &files)
			if err := run(e, tt.args...); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(files, map[string]string{tt.name: "from stdin\n"}) {
				t.Errorf("files = %v", files)
			}
			if got := e.Stdout.String(); got != "https://bitbucket.org/acme/workspace/snippets/new1/x\n" {
				t.Errorf("stdout = %q", got)
			}
		})
	}
}

func TestCreatePublicWorkspaceWeb(t *testing.T) {
	e := setup(t).TTY()
	writeFiles(t, map[string]string{"a.sh": "echo a\n"})
	var fields map[string][]string
	var files map[string]string
	stubCreate(t, e, "other", &fields, &files)

	if err := run(e, "create", "a.sh", "-p", "--workspace", "other", "-w"); err != nil {
		t.Fatal(err)
	}
	if fields["is_private"][0] != "false" {
		t.Errorf("fields = %v", fields)
	}
	if got := e.Stderr.String(); !strings.Contains(got, "✓ Created public gist a.sh\n") {
		t.Errorf("stderr = %q", got)
	}
	if len(e.Browser.URLs) != 1 {
		t.Errorf("opened %v", e.Browser.URLs)
	}
}

// stubUpdate captures the multipart PUT to snippets/acme/<id>.
func stubUpdate(t *testing.T, e *cmdtest.Env, id string, fields *map[string][]string, files *map[string]string) {
	e.HTTP.Register(httpmock.REST("PUT", "snippets/acme/"+id), func(req *http.Request) (*http.Response, error) {
		*fields, *files = formOf(t, req)
		return httpmock.StringResponse(js(snippet(id, "x", true, updated)))(req)
	})
}

func editorScript(t *testing.T, content string) {
	script := filepath.Join(t.TempDir(), "editor.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf '"+content+"' > \"$1\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BB_EDITOR", script)
}

func TestEditFlags(t *testing.T) {
	e := setup(t)
	writeFiles(t, map[string]string{"new.txt": "brand new\n"})
	stubSnippet(e, snippet("abcd", "Script", false, updated, "a.sh", "b.sh"), nil)
	var fields map[string][]string
	var files map[string]string
	stubUpdate(t, e, "abcd", &fields, &files)

	if err := run(e, "edit", "abcd", "-a", "new.txt", "-r", "b.sh", "-d", "Renamed title"); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(fields, map[string][]string{"title": {"Renamed title"}, "files": {"b.sh"}}) {
		t.Errorf("fields = %v", fields)
	}
	if !reflect.DeepEqual(files, map[string]string{"new.txt": "brand new\n"}) {
		t.Errorf("files = %v", files)
	}
}

func TestEditInEditor(t *testing.T) {
	e := setup(t)
	editorScript(t, "echo edited\\n")
	stubSnippet(e, snippet("abcd", "Script", false, updated, "a.sh", "b.sh"), map[string]string{"a.sh": "echo a\n"})
	var fields map[string][]string
	var files map[string]string
	stubUpdate(t, e, "abcd", &fields, &files)

	if err := run(e, "edit", "abcd", "-f", "a.sh"); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(files, map[string]string{"a.sh": "echo edited\n"}) || len(fields) != 0 {
		t.Errorf("fields = %v, files = %v", fields, files)
	}
}

func TestEditPicksFileInTerminal(t *testing.T) {
	e := setup(t).TTY()
	editorScript(t, "echo b2\\n")
	stubSnippet(e, snippet("abcd", "Script", false, updated, "a.sh", "b.sh"), map[string]string{"b.sh": "echo b\n"})
	e.Prompter.RegisterSelect("Edit which file?", []string{"a.sh", "b.sh"}, func(_, _ string, _ []string) (int, error) { return 1, nil })
	var fields map[string][]string
	var files map[string]string
	stubUpdate(t, e, "abcd", &fields, &files)
	if err := run(e, "edit", "abcd"); err != nil {
		t.Fatal(err)
	}
	if files["b.sh"] != "echo b2\n" {
		t.Errorf("files = %v", files)
	}
}

func TestEditNoChanges(t *testing.T) {
	e := setup(t).TTY()
	editorScript(t, "echo a\\n")
	stubSnippet(e, snippet("abcd", "Script", false, updated, "a.sh"), map[string]string{"a.sh": "echo a\n"})
	if err := run(e, "edit", "abcd"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stderr.String(); got != "No changes made.\n" {
		t.Errorf("stderr = %q", got)
	}
}

func TestEditErrors(t *testing.T) {
	t.Run("remove missing file", func(t *testing.T) {
		e := setup(t)
		stubSnippet(e, snippet("abcd", "Script", false, updated, "a.sh"), nil)
		err := run(e, "edit", "abcd", "-r", "nope.sh")
		if want := `gist has no file "nope.sh"; files: a.sh`; err == nil || err.Error() != want {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("which file, piped", func(t *testing.T) {
		e := setup(t)
		stubSnippet(e, snippet("abcd", "Script", false, updated, "a.sh", "b.sh"), nil)
		err := run(e, "edit", "abcd")
		if want := "unsure what file to edit; either specify --filename or run interactively"; err == nil || err.Error() != want {
			t.Errorf("err = %v", err)
		}
	})
}

func TestRename(t *testing.T) {
	e := setup(t)
	stubSnippet(e, snippet("abcd", "Script", false, updated, "a.sh", "b.sh"), map[string]string{"a.sh": "echo a\n"})
	var fields map[string][]string
	var files map[string]string
	stubUpdate(t, e, "abcd", &fields, &files)

	if err := run(e, "rename", "abcd", "a.sh", "c.sh"); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(fields, map[string][]string{"files": {"a.sh"}}) || !reflect.DeepEqual(files, map[string]string{"c.sh": "echo a\n"}) {
		t.Errorf("fields = %v, files = %v", fields, files)
	}
}

func TestRenameErrors(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"rename", "abcd", "nope.sh", "c.sh"}, `gist has no file "nope.sh"; files: a.sh, b.sh`},
		{[]string{"rename", "abcd", "a.sh", "b.sh"}, `gist already has a file named "b.sh"`},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			e := setup(t)
			stubSnippet(e, snippet("abcd", "Script", false, updated, "a.sh", "b.sh"), nil)
			err := run(e, tt.args...)
			if err == nil || err.Error() != tt.want {
				t.Errorf("err = %v", err)
			}
		})
	}
}

func TestDelete(t *testing.T) {
	t.Run("--yes", func(t *testing.T) {
		e := setup(t).TTY()
		stubSnippet(e, snippet("abcd", "Script", false, updated, "a.sh"), nil)
		e.HTTP.Register(httpmock.REST("DELETE", "snippets/acme/abcd"), httpmock.StatusStringResponse(204, ""))
		if err := run(e, "delete", "abcd", "--yes"); err != nil {
			t.Fatal(err)
		}
		if got := e.Stdout.String(); got != "✓ Gist \"Script\" deleted\n" {
			t.Errorf("stdout = %q", got)
		}
	})
	t.Run("confirm", func(t *testing.T) {
		e := setup(t).TTY()
		stubSnippet(e, snippet("abcd", "Script", false, updated, "a.sh"), nil)
		e.Prompter.RegisterConfirm(`Delete "Script" gist?`, func(_ string, _ bool) (bool, error) { return true, nil })
		e.HTTP.Register(httpmock.REST("DELETE", "snippets/acme/abcd"), httpmock.StatusStringResponse(204, ""))
		if err := run(e, "delete", "abcd"); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("needs --yes when piped", func(t *testing.T) {
		e := setup(t)
		err := run(e, "delete", "abcd")
		if want := "--yes required when not running interactively"; err == nil || err.Error() != want {
			t.Errorf("err = %v", err)
		}
	})
}

func TestClone(t *testing.T) {
	e := setup(t)
	remotes := t.TempDir()
	src := t.TempDir()
	cmdtest.Git(t, src, "init", "--quiet")
	if err := os.WriteFile(filepath.Join(src, "a.sh"), []byte("echo a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmdtest.Git(t, src, "add", ".")
	cmdtest.Git(t, src, "commit", "--quiet", "-m", "init")
	cmdtest.Git(t, src, "clone", "--quiet", "--bare", src, filepath.Join(remotes, "snippets/acme/abcd.git"))
	cmdtest.Git(t, remotes, "config", "--global", "url.file://"+remotes+"/.insteadOf", "https://bitbucket.org/")
	t.Chdir(t.TempDir())
	stubSnippet(e, snippet("abcd", "Script", false, updated, "a.sh"), nil)

	if err := run(e, "clone", "abcd"); err != nil {
		t.Fatalf("%v\n%s", err, e.Stderr.String())
	}
	if b, err := os.ReadFile("abcd/a.sh"); err != nil || string(b) != "echo a\n" {
		t.Errorf("clone missing a.sh: %v %q", err, b)
	}
}
