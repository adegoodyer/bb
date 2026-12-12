package api_test

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

func loggedIn(t *testing.T) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	return e
}

func run(t *testing.T, e *cmdtest.Env, args string) error {
	t.Helper()
	return cmdtest.Run(root.NewCmdRoot(e.Factory), args)
}

func body(t *testing.T, e *cmdtest.Env, i int) string {
	t.Helper()
	b, err := io.ReadAll(e.HTTP.Requests[i].Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestGetRawWhenPiped(t *testing.T) {
	e := loggedIn(t)
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets"), httpmock.StringResponse(`{"slug":"widgets"}`))

	if err := run(t, e, "api repositories/acme/widgets"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); got != `{"slug":"widgets"}` {
		t.Errorf("stdout = %q", got)
	}
	req := e.HTTP.Requests[0]
	if got := req.URL.String(); got != "https://api.bitbucket.org/2.0/repositories/acme/widgets" {
		t.Errorf("url = %s", got)
	}
	if _, tok, _ := req.BasicAuth(); tok != "ATATT-secret" {
		t.Errorf("request not authenticated")
	}
}

func TestErrorResponse(t *testing.T) {
	e := loggedIn(t)
	errBody := `{"type":"error","error":{"message":"Repository acme/nope not found"}}`
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/nope"), httpmock.StatusStringResponse(404, errBody))

	err := run(t, e, "api repositories/acme/nope")

	if err != cmdutil.ErrSilent {
		t.Fatalf("err = %v, want ErrSilent", err)
	}
	if got := e.Stdout.String(); got != errBody {
		t.Errorf("stdout = %q", got)
	}
	if got := e.Stderr.String(); got != "bb: Repository acme/nope not found (HTTP 404)\n" {
		t.Errorf("stderr = %q", got)
	}
}

func assertJSON(t *testing.T, got, want string) {
	t.Helper()
	var g, w any
	if err := json.Unmarshal([]byte(got), &g); err != nil {
		t.Fatalf("invalid JSON %q: %v", got, err)
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(g, w) {
		t.Errorf("JSON:\n%s\nwant:\n%s", got, want)
	}
}

func TestFieldsAsQueryForGet(t *testing.T) {
	e := loggedIn(t)
	e.HTTP.Register(httpmock.REST("GET", "user/workspaces"), httpmock.StringResponse(`{}`))

	if err := run(t, e, "api -X GET user/workspaces -f pagelen=10 -F q=name~\"x\""); err != nil {
		t.Fatal(err)
	}
	req := e.HTTP.Requests[0]
	if req.Method != "GET" || req.URL.Query().Get("pagelen") != "10" || req.URL.Query().Get("q") != `name~"x"` {
		t.Errorf("got %s %s", req.Method, req.URL)
	}
}

func TestFieldsAsJSONBody(t *testing.T) {
	e := loggedIn(t)
	e.HTTP.Register(httpmock.REST("POST", "repositories/acme/widgets/pullrequests"), httpmock.StringResponse(`{"id":7}`))

	args := "api repositories/acme/widgets/pullrequests" +
		" -f title=Fix -f source[branch][name]=feat -F close_source_branch=true -F priority=3 -F draft=null" +
		" -F reviewers[][uuid]={a} -F reviewers[][uuid]={b} -f labels[]=x -f labels[]=y"
	if err := run(t, e, args); err != nil {
		t.Fatal(err)
	}
	if got := e.HTTP.Requests[0].Header.Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
	assertJSON(t, body(t, e, 0), `{
		"title": "Fix",
		"source": {"branch": {"name": "feat"}},
		"close_source_branch": true,
		"priority": 3,
		"draft": null,
		"reviewers": [{"uuid": "{a}"}, {"uuid": "{b}"}],
		"labels": ["x", "y"]
	}`)
}

func TestFieldsWithExplicitMethod(t *testing.T) {
	e := loggedIn(t)
	e.HTTP.Register(httpmock.REST("PUT", "repositories/acme/widgets"), httpmock.StringResponse(`{}`))

	if err := run(t, e, "api -X PUT repositories/acme/widgets -f description=hi"); err != nil {
		t.Fatal(err)
	}
	assertJSON(t, body(t, e, 0), `{"description":"hi"}`)
}

func TestFieldFromFile(t *testing.T) {
	e := loggedIn(t)
	path := filepath.Join(t.TempDir(), "desc.md")
	if err := os.WriteFile(path, []byte("line1\nline2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	e.HTTP.Register(httpmock.REST("POST", "repositories/acme/widgets/pullrequests"), httpmock.StringResponse(`{}`))

	if err := run(t, e, "api repositories/acme/widgets/pullrequests -F description=@"+path); err != nil {
		t.Fatal(err)
	}
	assertJSON(t, body(t, e, 0), `{"description":"line1\nline2\n"}`)
}

func stubPages(e *cmdtest.Env) {
	e.HTTP.Register(httpmock.QueryMatcher("GET", "repositories/acme", map[string]string{"page": ""}),
		httpmock.StringResponse(`{"pagelen":1,"values":[{"slug":"a"}],"next":"https://api.bitbucket.org/2.0/repositories/acme?page=2"}`))
	e.HTTP.Register(httpmock.QueryMatcher("GET", "repositories/acme", map[string]string{"page": "2"}),
		httpmock.StringResponse(`{"pagelen":1,"values":[{"slug":"b"}]}`))
}

func TestPaginateJoinsValues(t *testing.T) {
	e := loggedIn(t)
	stubPages(e)

	if err := run(t, e, "api repositories/acme --paginate"); err != nil {
		t.Fatal(err)
	}
	assertJSON(t, e.Stdout.String(), `[{"slug":"a"},{"slug":"b"}]`)
}

func TestPaginateSlurp(t *testing.T) {
	e := loggedIn(t)
	stubPages(e)

	if err := run(t, e, "api repositories/acme --paginate --slurp"); err != nil {
		t.Fatal(err)
	}
	assertJSON(t, e.Stdout.String(), `[
		{"pagelen":1,"values":[{"slug":"a"}],"next":"https://api.bitbucket.org/2.0/repositories/acme?page=2"},
		{"pagelen":1,"values":[{"slug":"b"}]}
	]`)
}

func TestPaginateFlagErrors(t *testing.T) {
	tests := []struct{ args, want string }{
		{"api -X POST repositories/acme --paginate", "the `--paginate` option is not supported for non-GET requests"},
		{"api repositories/acme --slurp", "`--slurp` requires `--paginate`"},
		{"api repositories/acme --paginate --slurp --jq .", "the `--slurp` option is not supported with `--jq` or `--template`"},
	}
	for _, tt := range tests {
		t.Run(tt.args, func(t *testing.T) {
			e := loggedIn(t)
			err := run(t, e, tt.args)
			if err == nil || err.Error() != tt.want {
				t.Errorf("err = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestJQ(t *testing.T) {
	e := loggedIn(t)
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets"), httpmock.StringResponse(`{"slug":"widgets","is_private":true}`))

	if err := run(t, e, "api repositories/acme/widgets --jq .slug"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); got != "widgets\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestJQWithPaginate(t *testing.T) {
	e := loggedIn(t)
	stubPages(e)

	if err := run(t, e, "api repositories/acme --paginate --jq .[].slug"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); got != "a\nb\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestTemplate(t *testing.T) {
	e := loggedIn(t)
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets"), httpmock.StringResponse(`{"slug":"widgets","full_name":"acme/widgets"}`))

	if err := run(t, e, "api repositories/acme/widgets --template {{.full_name}}"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); got != "acme/widgets" {
		t.Errorf("stdout = %q", got)
	}
}

func TestPrettyPrintWhenColorEnabled(t *testing.T) {
	e := loggedIn(t)
	e.IO.SetStdoutTTY(true)
	e.IO.SetColorEnabled(true)
	e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StringResponse(`{"nickname":"monalisa","has_2fa_enabled":null}`))

	if err := run(t, e, "api user"); err != nil {
		t.Fatal(err)
	}
	got := e.Stdout.String()
	if !strings.Contains(got, "\x1b[") {
		t.Errorf("no colour in %q", got)
	}
	plain := regexp.MustCompile("\x1b\\[[0-9;]*m").ReplaceAllString(got, "")
	want := "{\n  \"nickname\": \"monalisa\",\n  \"has_2fa_enabled\": null\n}\n"
	if plain != want {
		t.Errorf("stdout without colour:\n%q\nwant:\n%q", plain, want)
	}
}

func TestHeaders(t *testing.T) {
	e := loggedIn(t)
	e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StringResponse(`{}`))

	if err := run(t, e, "api user -H Accept:text/plain -H X-Custom:a=b"); err != nil {
		t.Fatal(err)
	}
	h := e.HTTP.Requests[0].Header
	if h.Get("Accept") != "text/plain" || h.Get("X-Custom") != "a=b" {
		t.Errorf("headers = %v", h)
	}
}

func TestInputFromStdin(t *testing.T) {
	e := loggedIn(t)
	e.Stdin.WriteString(`{"name":"x"}`)
	e.HTTP.Register(httpmock.QueryMatcher("POST", "snippets/acme", map[string]string{"title": "t"}), httpmock.StringResponse(`{}`))

	if err := run(t, e, "api snippets/acme --input - -f title=t"); err != nil {
		t.Fatal(err)
	}
	if got := body(t, e, 0); got != `{"name":"x"}` {
		t.Errorf("body = %q", got)
	}
	if got := e.HTTP.Requests[0].Header.Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
}

func TestIncludeHeaders(t *testing.T) {
	e := loggedIn(t)
	e.HTTP.Register(httpmock.REST("GET", "user"),
		httpmock.WithHeader(httpmock.StringResponse(`{"a":1}`), "X-Request-Id", "abc"))

	if err := run(t, e, "api user -i"); err != nil {
		t.Fatal(err)
	}
	want := "HTTP/1.1 200 OK\nContent-Type: application/json\nX-Request-Id: abc\n\n{\"a\":1}"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%q\nwant:\n%q", got, want)
	}
}

func TestSilent(t *testing.T) {
	e := loggedIn(t)
	e.HTTP.Register(httpmock.REST("DELETE", "repositories/acme/widgets"), httpmock.StatusStringResponse(204, ""))

	if err := run(t, e, "api -X DELETE repositories/acme/widgets --silent"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); got != "" {
		t.Errorf("stdout = %q", got)
	}
}

func host(h string) httpmock.Matcher {
	return func(req *http.Request) bool { return req.URL.Host == h }
}

// Credentials go only to Bitbucket: not to a host Bitbucket redirects to
// (download storage, for example) or to an absolute URL elsewhere.
func TestCredentialsStayOnBitbucket(t *testing.T) {
	t.Run("redirect to another host", func(t *testing.T) {
		e := loggedIn(t)
		e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/downloads/app.zip"), func(req *http.Request) (*http.Response, error) {
			res, _ := httpmock.StatusStringResponse(302, "")(req)
			res.Header.Set("Location", "https://files.example.com/app.zip?signature=abc")
			return res, nil
		})
		e.HTTP.Register(host("files.example.com"), httpmock.StringResponse("zip bytes"))
		if err := run(t, e, "api repositories/acme/widgets/downloads/app.zip"); err != nil {
			t.Fatal(err)
		}
		if got := e.HTTP.Requests[0].Header.Get("Authorization"); got == "" {
			t.Error("request to api.bitbucket.org had no credentials")
		}
		if got := e.HTTP.Requests[1].Header.Get("Authorization"); got != "" {
			t.Errorf("credentials sent to %s: %q", e.HTTP.Requests[1].URL.Host, got)
		}
		if e.Stdout.String() != "zip bytes" {
			t.Errorf("stdout = %q", e.Stdout.String())
		}
	})
	t.Run("absolute URL on another host", func(t *testing.T) {
		e := loggedIn(t)
		e.HTTP.Register(host("example.com"), httpmock.StringResponse("{}"))
		if err := run(t, e, "api https://example.com/thing"); err != nil {
			t.Fatal(err)
		}
		if got := e.HTTP.Requests[0].Header.Get("Authorization"); got != "" {
			t.Errorf("credentials sent to example.com: %q", got)
		}
	})
}
