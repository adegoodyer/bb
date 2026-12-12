package edit_test

import (
	"reflect"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/pr/prtest"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

func run(e *cmdtest.Env, args ...string) error {
	return cmdtest.RunArgs(root.NewCmdRoot(e.Factory), append([]string{"pr", "edit", "12", "-R", "acme/widgets"}, args...)...)
}

func stubPut(e *cmdtest.Env, got *map[string]any) {
	e.HTTP.Register(httpmock.REST("PUT", "repositories/acme/widgets/pullrequests/12"), prtest.Capture(got, prtest.JSON(prtest.PR())))
}

func TestEditTitleBodyBase(t *testing.T) {
	e := prtest.Setup(t)
	var body map[string]any
	stubPut(e, &body)

	if err := run(e, "-t", "New title", "-b", "New body", "-B", "develop"); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"title": "New title", "description": "New body", "destination": map[string]any{"branch": map[string]any{"name": "develop"}}}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("PUT body = %v", body)
	}
	if got := e.Stdout.String(); got != "https://bitbucket.org/acme/widgets/pull-requests/12\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestEditReviewers(t *testing.T) {
	e := prtest.Setup(t, func(pr map[string]any) {
		pr["reviewers"] = []any{
			map[string]any{"uuid": "{octo}", "nickname": "octocat", "display_name": "Octo Cat"},
			map[string]any{"uuid": "{lazy}", "nickname": "lazy"},
		}
	})
	e.HTTP.Register(httpmock.REST("GET", "workspaces/acme/members"), httpmock.StringResponse(`{"values":[{"user":{"uuid":"{hubot}","nickname":"hubot"}}]}`))
	var body map[string]any
	stubPut(e, &body)

	if err := run(e, "--add-reviewer", "hubot", "--remove-reviewer", "Octo Cat"); err != nil {
		t.Fatal(err)
	}
	want := []any{map[string]any{"uuid": "{lazy}"}, map[string]any{"uuid": "{hubot}"}}
	if !reflect.DeepEqual(body["reviewers"], want) || body["title"] != "Fix the thing" {
		t.Errorf("PUT body = %v", body)
	}
}

func TestEditRemoveUnknownReviewer(t *testing.T) {
	e := prtest.Setup(t)
	err := run(e, "--remove-reviewer", "nobody")
	if want := `"nobody" is not a reviewer of acme/widgets#12`; err == nil || err.Error() != want {
		t.Errorf("err = %v", err)
	}
}

func TestEditNeedsFieldWhenPiped(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	err := run(e)
	if want := "field to edit flag required when not running interactively"; err == nil || err.Error() != want {
		t.Errorf("err = %v", err)
	}
}

func TestEditInteractive(t *testing.T) {
	e := prtest.Setup(t).TTY()
	e.Prompter.RegisterMultiSelect("What would you like to edit?", nil, []string{"Title", "Body", "Base branch", "Reviewers"},
		func(_ string, _, _ []string) ([]int, error) { return []int{0}, nil })
	e.Prompter.RegisterInput("Title", func(_, def string) (string, error) {
		if def != "Fix the thing" {
			t.Errorf("default = %q", def)
		}
		return "Retitled", nil
	})
	var body map[string]any
	stubPut(e, &body)

	if err := run(e); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(body, map[string]any{"title": "Retitled"}) {
		t.Errorf("PUT body = %v", body)
	}
}
