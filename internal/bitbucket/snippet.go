package bitbucket

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"sort"
	"time"
)

type Snippet struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	IsPrivate bool      `json:"is_private"`
	CreatedOn time.Time `json:"created_on"`
	UpdatedOn time.Time `json:"updated_on"`
	Files     map[string]struct {
		Links struct {
			Self struct {
				Href string `json:"href"`
			} `json:"self"`
		} `json:"links"`
	} `json:"files"`
	Owner struct {
		Username string `json:"username"`
		Nickname string `json:"nickname"`
	} `json:"owner"`
	Links struct {
		HTML struct {
			Href string `json:"href"`
		} `json:"html"`
		Clone []struct {
			Name string `json:"name"`
			Href string `json:"href"`
		} `json:"clone"`
	} `json:"links"`
}

// FileNames returns the snippet's file names, sorted.
func (s *Snippet) FileNames() []string {
	names := make([]string, 0, len(s.Files))
	for n := range s.Files {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func (s *Snippet) CloneURL(protocol string) string {
	for _, c := range s.Links.Clone {
		if c.Name == protocol {
			return c.Href
		}
	}
	return ""
}

// SnippetFile is a file to upload.
type SnippetFile struct {
	Name    string
	Content []byte
}

func snippetsPath(workspace string) string { return "snippets/" + url.PathEscape(workspace) }

func snippetPath(workspace, id string) string {
	return snippetsPath(workspace) + "/" + url.PathEscape(id)
}

// ListSnippets asks for each snippet's files, which lists leave out by default.
// "values.files" alone returns an empty object.
func (c *Client) ListSnippets(ctx context.Context, workspace string, limit int) ([]Snippet, error) {
	var out []Snippet
	err := c.Paginate(ctx, fmt.Sprintf("%s?pagelen=%d&fields=%%2Bvalues.files.*", snippetsPath(workspace), min(limit, 100)), func(values json.RawMessage) (bool, error) {
		var page []Snippet
		if err := json.Unmarshal(values, &page); err != nil {
			return false, err
		}
		out = append(out, page...)
		return len(out) < limit, nil
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out, err
}

func (c *Client) GetSnippet(ctx context.Context, workspace, id string) (*Snippet, error) {
	var s Snippet
	if err := c.REST(ctx, http.MethodGet, snippetPath(workspace, id), nil, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

func (c *Client) SnippetFileContent(ctx context.Context, workspace, id, name string) ([]byte, error) {
	return c.Raw(ctx, snippetPath(workspace, id)+"/files/"+url.PathEscape(name))
}

func (c *Client) DeleteSnippet(ctx context.Context, workspace, id string) error {
	_, _, err := c.send(ctx, http.MethodDelete, snippetPath(workspace, id), nil, nil)
	return err
}

// CreateSnippet posts a multipart/form-data snippet with the given fields and files.
func (c *Client) CreateSnippet(ctx context.Context, workspace string, fields map[string]string, files []SnippetFile) (*Snippet, error) {
	return c.snippetMultipart(ctx, http.MethodPost, snippetsPath(workspace), fields, files, nil)
}

// UpdateSnippet changes fields, adds or replaces files, and deletes the named files.
func (c *Client) UpdateSnippet(ctx context.Context, workspace, id string, fields map[string]string, files []SnippetFile, deletes []string) (*Snippet, error) {
	return c.snippetMultipart(ctx, http.MethodPut, snippetPath(workspace, id), fields, files, deletes)
}

func (c *Client) snippetMultipart(ctx context.Context, method, path string, fields map[string]string, files []SnippetFile, deletes []string) (*Snippet, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if err := w.WriteField(k, fields[k]); err != nil {
			return nil, err
		}
	}
	for _, name := range deletes {
		if err := w.WriteField("files", name); err != nil {
			return nil, err
		}
	}
	for _, f := range files {
		part, err := w.CreateFormFile("file", f.Name)
		if err != nil {
			return nil, err
		}
		if _, err := part.Write(f.Content); err != nil {
			return nil, err
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, method, c.URL(path), &buf)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Accept", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode >= 300 {
		return nil, HandleHTTPError(res)
	}
	var s Snippet
	b, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	if len(bytes.TrimSpace(b)) > 0 {
		if err := json.Unmarshal(b, &s); err != nil {
			return nil, err
		}
	}
	return &s, nil
}
