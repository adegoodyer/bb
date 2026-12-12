package comment_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/pr/prtest"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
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
