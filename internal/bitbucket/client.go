// Package bitbucket is a small client for the Bitbucket Cloud REST API 2.0.
package bitbucket

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const DefaultBaseURL = "https://api.bitbucket.org/2.0/"

// AuthTransport adds a User-Agent to every request, and credentials to those
// for Bitbucket's own hosts - never to a host Bitbucket redirects to, such as
// download storage. Basic auth when Email is set (API token), Bearer otherwise
// (access token).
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
	if t.Token != "" && req.Header.Get("Authorization") == "" && credentialHost(req.URL) {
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

// credentialHost reports whether u is a Bitbucket host that may receive the
// user's credentials: HTTPS to api.bitbucket.org or bitbucket.org only.
func credentialHost(u *url.URL) bool {
	if u.Scheme != "https" {
		return false
	}
	switch strings.ToLower(u.Hostname()) {
	case "api.bitbucket.org", "bitbucket.org":
		return true
	}
	return false
}

type Client struct {
	http    *http.Client
	baseURL string
}

func NewClient(h *http.Client) *Client {
	guarded := *h
	guarded.CheckRedirect = refuseMethodChange
	return &Client{http: &guarded, baseURL: DefaultBaseURL}
}

// refuseMethodChange stops Go from following a 301/302/303 on a write by re-sending it
// as a GET, which would report success without the write having happened.
func refuseMethodChange(req *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return errors.New("stopped after 10 redirects")
	}
	if orig := via[0]; req.Method != orig.Method {
		return fmt.Errorf("Bitbucket redirected %s %s to %s; refusing to follow it as a %s", orig.Method, orig.URL, req.URL, req.Method) //nolint:staticcheck // proper noun
	}
	return nil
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
	// MissingScopes is set when a 403 says the token lacks scopes.
	MissingScopes []string
}

const tokenURL = "https://id.atlassian.com/manage-profile/security/api-tokens"

func (e *HTTPError) Error() string {
	if n := len(e.MissingScopes); n > 0 {
		scopes, noun, pronoun := e.MissingScopes[0], "scope", "it"
		if n > 1 {
			scopes = strings.Join(e.MissingScopes[:n-1], ", ") + " and " + e.MissingScopes[n-1]
			noun, pronoun = "scopes", "them"
		}
		return fmt.Sprintf("your API token is missing the %s %s\ncreate a token with %s at %s, then run: bb auth login", scopes, noun, pronoun, tokenURL)
	}
	if e.StatusCode == http.StatusUnauthorized && strings.Contains(e.Message, "registered email") {
		return "the email doesn't match the Atlassian account that created the API token\n" +
			"use that account's email: set BB_EMAIL, or run bb auth login"
	}
	msg := e.Message
	switch {
	case msg != "":
	case e.StatusCode == http.StatusPaymentRequired:
		// Bitbucket's answer, with no message, when the plan lacks a feature.
		msg = "this isn't available on the workspace's Bitbucket plan"
	default:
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
			e.MissingScopes = missingScopes(db)
		}
	}
	return e
}

// missingScopes reads Bitbucket's {"required": [...], "granted": [...]} 403 detail.
func missingScopes(detail []byte) []string {
	var d struct {
		Required []string `json:"required"`
		Granted  []string `json:"granted"`
	}
	if json.Unmarshal(detail, &d) != nil {
		return nil
	}
	granted := map[string]bool{}
	for _, g := range d.Granted {
		granted[g] = true
	}
	var missing []string
	for _, r := range d.Required {
		if !granted[r] {
			missing = append(missing, r)
		}
	}
	return missing
}
