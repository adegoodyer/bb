package search_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

func setup(t *testing.T) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	t.Setenv("BB_WORKSPACE", "acme")
	return e
}

func run(e *cmdtest.Env, args ...string) error {
	return cmdtest.RunArgs(root.NewCmdRoot(e.Factory), append([]string{"search"}, args...)...)
}

const page1 = `{"id":"req-1","metadata":{"total_count":8},"pagination":{"has_more":true,"next_cursor":"cur-2"},
 "matched_files":[{"path":"cmd/root.go","url":"https://bitbucket.org/acme/widgets/src/abc/cmd/root.go","matched_chunks":[
   {"source_code":"package cmd\n\nfunc NewCmdRoot() {\n","line_range":{"start":10,"end":12},"matched_line_numbers":[12]}]}]}`

const page2 = `{"id":"req-1","pagination":{"has_more":false},
 "matched_files":[{"path":"README.md","url":"https://bitbucket.org/acme/gadgets/src/def/README.md","matched_chunks":[
   {"source_code":"Call NewCmdRoot to start.\n","line_range":{"start":3,"end":3},"matched_line_numbers":[]}]}]}`

// stubSearch captures each POST body in order.
func stubSearch(e *cmdtest.Env, bodies *[]map[string]any, responses ...string) {
	for _, resp := range responses {
		r := resp
		e.HTTP.Register(httpmock.REST("POST", "workspaces/acme/codesearch"), func(req *http.Request) (*http.Response, error) {
			b, _ := io.ReadAll(req.Body)
			var m map[string]any
			_ = json.Unmarshal(b, &m)
			*bodies = append(*bodies, m)
			return httpmock.StringResponse(r)(req)
		})
	}
}

func TestCodePiped(t *testing.T) {
	e := setup(t)
	var bodies []map[string]any
	stubSearch(e, &bodies, page1, page2)
	if err := run(e, "code", "NewCmdRoot"); err != nil {
		t.Fatal(err)
	}
	want := "acme/widgets:cmd/root.go:12: func NewCmdRoot() {\n" +
		"acme/gadgets:README.md:3: Call NewCmdRoot to start.\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%q\nwant:\n%q", got, want)
	}
	if len(bodies) != 2 || bodies[1]["request_id"] != "req-1" || bodies[1]["pagination"].(map[string]any)["next_cursor"] != "cur-2" {
		t.Errorf("second page request = %v", bodies)
	}
}

func TestCodeTTY(t *testing.T) {
	e := setup(t).TTY()
	var bodies []map[string]any
	stubSearch(e, &bodies, page1, page2)
	if err := run(e, "code", "NewCmdRoot"); err != nil {
		t.Fatal(err)
	}
	want := "\nShowing 2 of 8 results\n\n" +
		"acme/widgets cmd/root.go\n" +
		"\t12: func NewCmdRoot() {\n\n" +
		"acme/gadgets README.md\n" +
		"\t3: Call NewCmdRoot to start.\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%q\nwant:\n%q", got, want)
	}
}

func TestCodeFilters(t *testing.T) {
	e := setup(t)
	var bodies []map[string]any
	e.HTTP.Register(httpmock.REST("POST", "workspaces/other/codesearch"), func(req *http.Request) (*http.Response, error) {
		b, _ := io.ReadAll(req.Body)
		var m map[string]any
		_ = json.Unmarshal(b, &m)
		bodies = append(bodies, m)
		return httpmock.StringResponse(`{"id":"r","pagination":{"has_more":false},"matched_files":[]}`)(req)
	})
	err := run(e, "code", "logr", "-R", "other/widgets", "--language", "go", "--extension", "go", "--filename", "main.go", "-L", "5")
	var noResults cmdutil.NoResultsError
	if !errors.As(err, &noResults) {
		t.Fatalf("err = %v", err)
	}
	want := map[string]any{
		"query": map[string]any{"search_term": "logr", "filters": map[string]any{"and": []any{
			map[string]any{"attribute": "repository", "eq": "widgets"},
			map[string]any{"attribute": "language", "eq": "go"},
			map[string]any{"attribute": "extension", "eq": "go"},
			map[string]any{"attribute": "path", "eq": "main.go"},
		}}},
		"config": map[string]any{"max_results": float64(5)},
	}
	if !reflect.DeepEqual(bodies[0], want) {
		t.Errorf("body = %v\nwant %v", bodies[0], want)
	}
}

func TestCodeSingleFilterAndJSON(t *testing.T) {
	e := setup(t)
	var bodies []map[string]any
	stubSearch(e, &bodies, page2)
	if err := run(e, "code", "x", "--language", "go", "--json", "repository,path,textMatches"); err != nil {
		t.Fatal(err)
	}
	if f := bodies[0]["query"].(map[string]any)["filters"]; !reflect.DeepEqual(f, map[string]any{"attribute": "language", "eq": "go"}) {
		t.Errorf("filters = %v", f)
	}
	want := `[{"path":"README.md","repository":{"nameWithOwner":"acme/gadgets"},"textMatches":[{"fragment":"Call NewCmdRoot to start.","line":3}]}]` + "\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout = %s", got)
	}
}

func TestCodeNoResults(t *testing.T) {
	e := setup(t)
	var bodies []map[string]any
	stubSearch(e, &bodies, `{"id":"r","pagination":{"has_more":false},"matched_files":[]}`)
	err := run(e, "code", "nothing")
	var noResults cmdutil.NoResultsError
	if !errors.As(err, &noResults) || err.Error() != "no code results matched your search" {
		t.Errorf("err = %v", err)
	}
}
