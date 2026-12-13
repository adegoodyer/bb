package comment_test

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/pr/prtest"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

const commentURL = "https://bitbucket.org/acme/widgets/pull-requests/12#comment-5"

func run(e *cmdtest.Env, args ...string) error {
	return cmdtest.RunArgs(root.NewCmdRoot(e.Factory), append([]string{"pr", "comment", "12", "-R", "acme/widgets"}, args...)...)
}

func stubCreate(e *cmdtest.Env, got *map[string]any) {
	e.HTTP.Register(httpmock.REST("POST", "repositories/acme/widgets/pullrequests/12/comments"),
		prtest.Capture(got, `{"id":5,"links":{"html":{"href":"`+commentURL+`"}}}`))
}

func raw(body map[string]any) any { return body["content"].(map[string]any)["raw"] }

func editorScript(t *testing.T, text string) {
	script := filepath.Join(t.TempDir(), "editor.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf '"+text+"' > \"$1\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BB_EDITOR", script)
}

func TestCommentBody(t *testing.T) {
	e := prtest.Setup(t)
	var body map[string]any
	stubCreate(e, &body)

	if err := run(e, "-b", "Looks good"); err != nil {
		t.Fatal(err)
	}
	if raw(body) != "Looks good" {
		t.Errorf("body = %v", body)
	}
	if got := e.Stdout.String(); got != commentURL+"\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestCommentBodyFileFromStdin(t *testing.T) {
	e := prtest.Setup(t)
	e.Stdin.WriteString("From stdin\n")
	var body map[string]any
	stubCreate(e, &body)
	if err := run(e, "-F", "-"); err != nil {
		t.Fatal(err)
	}
	if raw(body) != "From stdin\n" {
		t.Errorf("body = %v", body)
	}
}

func TestCommentEditor(t *testing.T) {
	for _, tt := range []struct {
		name string
		args []string
		tty  bool
	}{{"--editor", []string{"-e"}, false}, {"no body in a terminal", nil, true}} {
		t.Run(tt.name, func(t *testing.T) {
			e := prtest.Setup(t)
			if tt.tty {
				e.TTY()
			}
			editorScript(t, "Written in editor\\n")
			var body map[string]any
			stubCreate(e, &body)
			if err := run(e, tt.args...); err != nil {
				t.Fatal(err)
			}
			if raw(body) != "Written in editor" {
				t.Errorf("body = %v", body)
			}
		})
	}
}

const myComments = `{"values":[
	{"id":3,"user":{"uuid":"{me}"},"content":{"raw":"first"}},
	{"id":4,"user":{"uuid":"{other}"},"content":{"raw":"theirs"}},
	{"id":5,"user":{"uuid":"{me}"},"content":{"raw":"mine, latest"}}
]}`

func stubMine(e *cmdtest.Env, comments string) {
	e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StringResponse(`{"uuid":"{me}"}`))
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pullrequests/12/comments"), httpmock.StringResponse(comments))
}

func TestCommentEditLast(t *testing.T) {
	e := prtest.Setup(t)
	stubMine(e, myComments)
	var body map[string]any
	e.HTTP.Register(httpmock.REST("PUT", "repositories/acme/widgets/pullrequests/12/comments/5"),
		prtest.Capture(&body, `{"id":5,"links":{"html":{"href":"`+commentURL+`"}}}`))

	if err := run(e, "--edit-last", "-b", "edited"); err != nil {
		t.Fatal(err)
	}
	if raw(body) != "edited" {
		t.Errorf("body = %v", body)
	}
	if got := e.Stdout.String(); got != commentURL+"\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestCommentEditLastNoneFound(t *testing.T) {
	t.Run("error", func(t *testing.T) {
		e := prtest.Setup(t)
		stubMine(e, `{"values":[]}`)
		err := run(e, "--edit-last", "-b", "x")
		if want := "no comments found for current user"; err == nil || err.Error() != want {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("--create-if-none", func(t *testing.T) {
		e := prtest.Setup(t)
		stubMine(e, `{"values":[]}`)
		var body map[string]any
		stubCreate(e, &body)
		if err := run(e, "--edit-last", "--create-if-none", "-b", "new"); err != nil {
			t.Fatal(err)
		}
		if raw(body) != "new" {
			t.Errorf("body = %v", body)
		}
	})
}

func TestCommentDeleteLast(t *testing.T) {
	t.Run("--yes", func(t *testing.T) {
		e := prtest.Setup(t)
		stubMine(e, myComments)
		e.HTTP.Register(httpmock.REST("DELETE", "repositories/acme/widgets/pullrequests/12/comments/5"), httpmock.StatusStringResponse(204, ""))
		if err := run(e, "--delete-last", "--yes"); err != nil {
			t.Fatal(err)
		}
		if got := e.Stderr.String(); got != "Comment deleted\n" {
			t.Errorf("stderr = %q", got)
		}
	})
	t.Run("confirm in a terminal", func(t *testing.T) {
		e := prtest.Setup(t).TTY()
		stubMine(e, myComments)
		e.Prompter.RegisterConfirm(`Delete the comment: "mine, latest"?`, func(_ string, _ bool) (bool, error) { return true, nil })
		e.HTTP.Register(httpmock.REST("DELETE", "repositories/acme/widgets/pullrequests/12/comments/5"), httpmock.StatusStringResponse(204, ""))
		if err := run(e, "--delete-last"); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("needs --yes when piped", func(t *testing.T) {
		e := cmdtest.New(t)
		e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
		err := run(e, "--delete-last")
		if want := "should provide --yes to confirm deletion in non-interactive mode"; err == nil || err.Error() != want {
			t.Errorf("err = %v", err)
		}
	})
}

func TestCommentWeb(t *testing.T) {
	e := prtest.Setup(t)
	if err := run(e, "--web"); err != nil {
		t.Fatal(err)
	}
	if want := "https://bitbucket.org/acme/widgets/pull-requests/12"; len(e.Browser.URLs) != 1 || e.Browser.URLs[0] != want {
		t.Errorf("opened %v", e.Browser.URLs)
	}
}

func TestCommentNeedsBodyWhenPiped(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	err := run(e)
	if want := "`--body`, `--body-file`, `--editor` or `--web` required when not running interactively"; err == nil || err.Error() != want {
		t.Errorf("err = %v", err)
	}
}

func stubDiff(e *cmdtest.Env, path, diff string) {
	e.HTTP.Register(httpmock.QueryMatcher("GET", "repositories/acme/widgets/pullrequests/12/diff", map[string]string{"path": path, "context": "1000000"}),
		httpmock.StringResponse(diff))
}

const (
	changedDiff = "diff --git a/main.go b/main.go\n--- a/main.go\n+++ b/main.go\n@@ -1,30 +1,20 @@\n line 1\n"
	newDiff     = "diff --git a/new.go b/new.go\nnew file mode 100644\n--- /dev/null\n+++ b/new.go\n@@ -0,0 +1 @@\n+x\n"
	removedDiff = "diff --git a/old.go b/old.go\ndeleted file mode 100644\n--- a/old.go\n+++ /dev/null\n@@ -1,3 +0,0 @@\n-x\n"
	binaryDiff  = "diff --git a/logo.png b/logo.png\nBinary files a/logo.png and b/logo.png differ\n"
)

func TestCommentInline(t *testing.T) {
	tests := []struct {
		name string
		args []string
		path string
		diff string
		want map[string]any
	}{
		{"line", []string{"--file", "main.go", "--line", "20"}, "main.go", changedDiff, map[string]any{"path": "main.go", "to": 20.0}},
		{"range", []string{"--file", "./main.go", "--line", "10:15"}, "main.go", changedDiff, map[string]any{"path": "main.go", "start_to": 10.0, "to": 15.0}},
		{"range of one", []string{"--file", "main.go", "--line", "10:10"}, "main.go", changedDiff, map[string]any{"path": "main.go", "to": 10.0}},
		{"old line", []string{"--file", "main.go", "--old-line", "30"}, "main.go", changedDiff, map[string]any{"path": "main.go", "from": 30.0}},
		{"old range", []string{"--file", "old.go", "--old-line", "1:3"}, "old.go", removedDiff, map[string]any{"path": "old.go", "start_from": 1.0, "from": 3.0}},
		{"new file of one line", []string{"--file", "new.go", "--line", "1"}, "new.go", newDiff, map[string]any{"path": "new.go", "to": 1.0}},
		{"whole file", []string{"--file", "logo.png"}, "logo.png", binaryDiff, map[string]any{"path": "logo.png"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := prtest.Setup(t)
			stubDiff(e, tt.path, tt.diff)
			var body map[string]any
			stubCreate(e, &body)
			if err := run(e, append(tt.args, "-b", "Why?")...); err != nil {
				t.Fatal(err)
			}
			if raw(body) != "Why?" || !reflect.DeepEqual(body["inline"], tt.want) {
				t.Errorf("body = %v, want inline %v", body, tt.want)
			}
		})
	}
}

func TestCommentInlineNotInDiff(t *testing.T) {
	tests := []struct {
		args       []string
		path, diff string
		want       string
	}{
		{[]string{"--file", "nope.go", "--line", "1"}, "nope.go", "", "nope.go isn't changed by pull request acme/widgets#12; to list the files that are, run: bb pr diff 12 --name-only"},
		{[]string{"--file", "main.go", "--line", "21"}, "main.go", changedDiff, "line 21 is past the end of main.go, which has 20 lines"},
		{[]string{"--file", "main.go", "--line", "5:21"}, "main.go", changedDiff, "line 21 is past the end of main.go, which has 20 lines"},
		{[]string{"--file", "main.go", "--old-line", "31"}, "main.go", changedDiff, "line 31 is past the end of main.go, which had 30 lines"},
		{[]string{"--file", "new.go", "--line", "2"}, "new.go", newDiff, "line 2 is past the end of new.go, which has 1 line"},
		{[]string{"--file", "new.go", "--old-line", "1"}, "new.go", newDiff, "new.go is a new file; use `--line` instead of `--old-line`"},
		{[]string{"--file", "old.go", "--line", "1"}, "old.go", removedDiff, "old.go was removed; use `--old-line` instead of `--line`"},
		{[]string{"--file", "logo.png", "--line", "1"}, "logo.png", binaryDiff, "logo.png has no lines to comment on; leave out the line to comment on the file"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			e := prtest.Setup(t)
			stubDiff(e, tt.path, tt.diff)
			if err := run(e, append(tt.args, "-b", "Why?")...); err == nil || err.Error() != tt.want {
				t.Errorf("err = %v", err)
			}
		})
	}
}

func TestCommentInlineFlagErrors(t *testing.T) {
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"--line", "1"}, "`--line` and `--old-line` can only be used with `--file`"},
		{[]string{"--file", "a", "--line", "1", "--old-line", "1"}, "specify only one of `--line` or `--old-line`"},
		{[]string{"--file", "a", "--edit-last"}, "`--file` cannot be combined with `--edit-last`, `--delete-last` or `--web`"},
		{[]string{"--file", "a", "--line", "0"}, "invalid argument \"0\" for \"--line\" flag: use a line number, or a range such as 10:15"},
		{[]string{"--file", "a", "--line", "15:10"}, "invalid argument \"15:10\" for \"--line\" flag: use a line number, or a range such as 10:15"},
		{[]string{"--file", "a", "--old-line", "x"}, "invalid argument \"x\" for \"--old-line\" flag: use a line number, or a range such as 10:15"},
	} {
		e := cmdtest.New(t)
		e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
		err := run(e, append(tt.args, "-b", "x")...)
		var flagErr *cmdutil.FlagError
		if !errors.As(err, &flagErr) || err.Error() != tt.want {
			t.Errorf("%v: err = %v, want %s", tt.args, err, tt.want)
		}
	}
}
