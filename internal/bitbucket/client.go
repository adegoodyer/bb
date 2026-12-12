// Package bitbucket is a small client for the Bitbucket Cloud REST API 2.0.
package bitbucket

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const DefaultBaseURL = "https://api.bitbucket.org/2.0/"

// AuthTransport adds credentials and a User-Agent to every request.
// Basic auth when Email is set (API token), Bearer otherwise (access token).
type AuthTransport struct {
	Base      http.RoundTripper
	Email     string
	Token     string
	UserAgent string
}

func (t *AuthTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	if t.UserAgent != "" {
		req.Header.Set("User-Agent", t.UserAgent)
	}
	if t.Token != "" && req.Header.Get("Authorization") == "" {
		if t.Email != "" {
			req.SetBasicAuth(t.Email, t.Token)
		} else {
			req.Header.Set("Authorization", "Bearer "+t.Token)
		}
	}
	base := t.Base
	if base == nil {
		base = http.DefaultTransport
	}
	return base.RoundTrip(req)
}

type Client struct {
	http    *http.Client
	baseURL string
}

func NewClient(h *http.Client) *Client {
	return &Client{http: h, baseURL: DefaultBaseURL}
}

// URL resolves a path relative to the API base; absolute URLs pass through.
func (c *Client) URL(path string) string {
	if strings.HasPrefix(path, "https://") || strings.HasPrefix(path, "http://") {
		return path
	}
	return c.baseURL + strings.TrimPrefix(path, "/")
}

// Do sends a raw request; non-2xx responses are returned, not turned into errors.
func (c *Client) Do(req *http.Request) (*http.Response, error) {
	return c.http.Do(req)
}

// REST sends body as JSON (if non-nil) and decodes a 2xx response into out (if non-nil).
func (c *Client) REST(ctx context.Context, method, path string, body io.Reader, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, c.URL(path), body)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode >= 300 {
		return HandleHTTPError(res)
	}
	if out == nil || res.StatusCode == http.StatusNoContent {
		return nil
	}
	return json.NewDecoder(res.Body).Decode(out)
}

// Paginate follows `next` links, calling fn with each page's `values`.
// fn returns false to stop early.
func (c *Client) Paginate(ctx context.Context, path string, fn func(values json.RawMessage) (bool, error)) error {
	next := path
	for next != "" {
		var page struct {
			Values json.RawMessage `json:"values"`
			Next   string          `json:"next"`
		}
		if err := c.REST(ctx, http.MethodGet, next, nil, &page); err != nil {
			return err
		}
		more, err := fn(page.Values)
		if err != nil || !more {
			return err
		}
		next = page.Next
	}
	return nil
}

// HTTPError is a non-2xx response, decoded from Bitbucket's error envelope.
type HTTPError struct {
	StatusCode int
	Message    string
	Detail     string
	RequestURL *url.URL
}

func (e *HTTPError) Error() string {
	msg := e.Message
	if msg == "" {
		msg = http.StatusText(e.StatusCode)
	}
	s := fmt.Sprintf("HTTP %d: %s (%s)", e.StatusCode, msg, e.RequestURL)
	if e.Detail != "" {
		s += "\n" + e.Detail
	}
	return s
}

// HandleHTTPError reads res.Body into an *HTTPError.
func HandleHTTPError(res *http.Response) error {
	e := &HTTPError{StatusCode: res.StatusCode, RequestURL: res.Request.URL}
	b, _ := io.ReadAll(res.Body)
	var env struct {
		Error struct {
			Message string `json:"message"`
			Detail  any    `json:"detail"`
		} `json:"error"`
	}
	if json.Unmarshal(b, &env) == nil {
		e.Message = env.Error.Message
		switch d := env.Error.Detail.(type) {
		case string:
			e.Detail = d
		case nil:
		default:
			db, _ := json.Marshal(d)
			e.Detail = string(db)
		}
	}
	return e
}
