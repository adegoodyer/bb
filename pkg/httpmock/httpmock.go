// Package httpmock is a stub registry implementing http.RoundTripper for tests.
package httpmock

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
)

type Matcher func(*http.Request) bool
type Responder func(*http.Request) (*http.Response, error)

type stub struct {
	desc    string
	match   Matcher
	respond Responder
	matched bool
	// optional stubs may go unused, or be used more than once.
	optional bool
}

type Registry struct {
	mu       sync.Mutex
	stubs    []*stub
	Requests []*http.Request
}

func (r *Registry) Register(m Matcher, resp Responder) {
	r.stubs = append(r.stubs, &stub{desc: fmt.Sprintf("stub #%d", len(r.stubs)+1), match: m, respond: resp})
}

// Optional registers a stub that Verify doesn't require, and that can be reused.
func (r *Registry) Optional(m Matcher, resp Responder) {
	r.stubs = append(r.stubs, &stub{desc: fmt.Sprintf("stub #%d", len(r.stubs)+1), match: m, respond: resp, optional: true})
}

// Verify fails the test if any registered stub was not used.
func (r *Registry) Verify(t testing.TB) {
	t.Helper()
	for _, s := range r.stubs {
		if !s.matched && !s.optional {
			t.Errorf("httpmock: %s was never matched", s.desc)
		}
	}
}

func (r *Registry) RoundTrip(req *http.Request) (*http.Response, error) {
	r.mu.Lock()
	var found *stub
	for _, s := range r.stubs {
		if (!s.matched || s.optional) && s.match(req) {
			found = s
			break
		}
	}
	if found != nil {
		found.matched = true
	}
	r.Requests = append(r.Requests, req)
	r.mu.Unlock()
	if found == nil {
		return nil, fmt.Errorf("httpmock: no stub for %s %s", req.Method, req.URL)
	}
	return found.respond(req)
}

func (r *Registry) Client() *http.Client { return &http.Client{Transport: r} }

// REST matches method and path (relative to /2.0/, query ignored).
func REST(method, path string) Matcher {
	return func(req *http.Request) bool {
		return strings.EqualFold(req.Method, method) &&
			strings.TrimPrefix(req.URL.Path, "/2.0/") == strings.TrimPrefix(path, "/")
	}
}

// QueryMatcher is REST plus an exact match on the given query values.
func QueryMatcher(method, path string, q map[string]string) Matcher {
	return func(req *http.Request) bool {
		if !REST(method, path)(req) {
			return false
		}
		for k, v := range q {
			if req.URL.Query().Get(k) != v {
				return false
			}
		}
		return true
	}
}

func StringResponse(body string) Responder { return StatusStringResponse(200, body) }

func StatusStringResponse(status int, body string) Responder {
	return func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: status,
			Proto:      "HTTP/1.1",
			Status:     fmt.Sprintf("%d %s", status, http.StatusText(status)),
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(bytes.NewBufferString(body)),
			Request:    req,
		}, nil
	}
}

func JSONResponse(v any) Responder {
	b, _ := json.Marshal(v)
	return StringResponse(string(b))
}

// WithHeader adds a response header to a responder.
func WithHeader(resp Responder, key, value string) Responder {
	return func(req *http.Request) (*http.Response, error) {
		res, err := resp(req)
		if err == nil {
			res.Header.Set(key, value)
		}
		return res, err
	}
}
