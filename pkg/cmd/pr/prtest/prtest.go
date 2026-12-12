// Package prtest builds pull request fixtures for pr command tests.
package prtest

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

// PR is a Bitbucket pull request JSON object for acme/widgets#12, modified by fns.
func PR(fns ...func(map[string]any)) map[string]any {
	pr := map[string]any{
		"id": 12, "title": "Fix the thing", "description": "Details", "state": "OPEN", "draft": false,
		"created_on": "2026-12-01T00:00:00Z", "updated_on": "2026-12-01T00:00:00Z",
		"author":      map[string]any{"uuid": "{author}", "nickname": "monalisa"},
		"source":      map[string]any{"branch": map[string]any{"name": "fix-thing"}, "commit": map[string]any{"hash": "abc123def456"}, "repository": map[string]any{"full_name": "acme/widgets"}},
		"destination": map[string]any{"branch": map[string]any{"name": "main"}, "repository": map[string]any{"full_name": "acme/widgets"}},
		"reviewers":   []any{},
		"links":       map[string]any{"html": map[string]any{"href": "https://bitbucket.org/acme/widgets/pull-requests/12"}},
	}
	for _, f := range fns {
		f(pr)
	}
	return pr
}

func JSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// Setup returns a logged-in environment with GET acme/widgets#12 stubbed.
func Setup(t *testing.T, fns ...func(map[string]any)) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets/pullrequests/12"), httpmock.StringResponse(JSON(PR(fns...))))
	return e
}

// Capture responds with resp and stores the decoded request body in *got.
func Capture(got *map[string]any, resp string) httpmock.Responder {
	return func(req *http.Request) (*http.Response, error) {
		if req.Body != nil {
			b, _ := io.ReadAll(req.Body)
			if len(b) > 0 {
				_ = json.Unmarshal(b, got)
			}
		}
		return httpmock.StringResponse(resp)(req)
	}
}
