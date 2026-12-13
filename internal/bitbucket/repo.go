package bitbucket

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

type Repository struct {
	UUID        string    `json:"uuid"`
	Slug        string    `json:"slug"`
	Name        string    `json:"name"`
	FullName    string    `json:"full_name"`
	Description string    `json:"description"`
	ForkPolicy  string    `json:"fork_policy"`
	IsPrivate   bool      `json:"is_private"`
	Language    string    `json:"language"`
	CreatedOn   time.Time `json:"created_on"`
	UpdatedOn   time.Time `json:"updated_on"`
	Size        int64     `json:"size"`
	Website     string    `json:"website"`
	MainBranch  *struct {
		Name string `json:"name"`
	} `json:"mainbranch"`
	Workspace struct {
		Slug string `json:"slug"`
		UUID string `json:"uuid"`
	} `json:"workspace"`
	Project *struct {
		Key  string `json:"key"`
		Name string `json:"name"`
	} `json:"project"`
	Parent *struct {
		FullName string `json:"full_name"`
		Slug     string `json:"slug"`
	} `json:"parent"`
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

// CloneURL returns the clone link for "https" or "ssh".
func (r *Repository) CloneURL(protocol string) string {
	for _, c := range r.Links.Clone {
		if c.Name == protocol {
			return c.Href
		}
	}
	return ""
}

func (r *Repository) DefaultBranch() string {
	if r.MainBranch != nil {
		return r.MainBranch.Name
	}
	return ""
}

func (c *Client) GetRepository(ctx context.Context, workspace, slug string) (*Repository, error) {
	var r Repository
	if err := c.REST(ctx, http.MethodGet, "repositories/"+url.PathEscape(workspace)+"/"+url.PathEscape(slug), nil, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// Readme is a README file found at a repository's root.
type Readme struct {
	Path    string
	Content string
}

var readmeRE = regexp.MustCompile(`(?i)^readme(\.|$)`)

// ErrNoReadme means the repository root has no README file.
var ErrNoReadme = errors.New("no README found")

// srcPath is where the files at ref (a branch, tag or commit) are. Bitbucket takes
// a name with a slash to end at the slash, so those are looked up for their commit.
func (c *Client) srcPath(ctx context.Context, workspace, slug, ref string) (string, error) {
	if strings.Contains(ref, "/") {
		var found struct {
			Target struct {
				Hash string `json:"hash"`
			} `json:"target"`
		}
		refs := repoPath(workspace, slug) + "/refs/"
		err := c.REST(ctx, http.MethodGet, refs+"branches/"+url.PathEscape(ref), nil, &found)
		if isNotFound(err) {
			err = c.REST(ctx, http.MethodGet, refs+"tags/"+url.PathEscape(ref), nil, &found)
		}
		if err != nil {
			return "", err
		}
		ref = found.Target.Hash
	}
	return repoPath(workspace, slug) + "/src/" + url.PathEscape(ref) + "/", nil
}

// GetFile returns the contents of a file at the root of ref.
func (c *Client) GetFile(ctx context.Context, workspace, slug, ref, name string) ([]byte, error) {
	base, err := c.srcPath(ctx, workspace, slug, ref)
	if err != nil {
		return nil, err
	}
	return c.Raw(ctx, base+url.PathEscape(name))
}

// GetReadme finds the first README* file at the root of ref and returns its contents.
func (c *Client) GetReadme(ctx context.Context, workspace, slug, ref string) (*Readme, error) {
	base, err := c.srcPath(ctx, workspace, slug, ref)
	if err != nil {
		return nil, err
	}
	var path string
	err = c.Paginate(ctx, base+"?pagelen=100", func(values json.RawMessage) (bool, error) {
		var entries []struct {
			Type string `json:"type"`
			Path string `json:"path"`
		}
		if err := json.Unmarshal(values, &entries); err != nil {
			return false, err
		}
		for _, e := range entries {
			if e.Type == "commit_file" && readmeRE.MatchString(e.Path) {
				path = e.Path
				return false, nil
			}
		}
		return true, nil
	})
	if err != nil {
		return nil, err
	}
	if path == "" {
		return nil, ErrNoReadme
	}
	b, err := c.Raw(ctx, base+url.PathEscape(path))
	if err != nil {
		return nil, err
	}
	return &Readme{Path: path, Content: string(b)}, nil
}

// Raw GETs path and returns the body as-is.
func (c *Client) Raw(ctx context.Context, path string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL(path), nil)
	if err != nil {
		return nil, err
	}
	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode >= 300 {
		return nil, HandleHTTPError(res)
	}
	return io.ReadAll(res.Body)
}

// ListRepositoriesOptions filters `GET /repositories/{workspace}`.
type ListRepositoriesOptions struct {
	Query string // BBQL, e.g. `is_private = true`
	Limit int
	// Keep filters results locally (for conditions BBQL can't express).
	Keep func(*Repository) bool
}

// ListRepositories returns up to Limit repositories, most recently updated first,
// and the server's total count for the query.
func (c *Client) ListRepositories(ctx context.Context, workspace string, opts ListRepositoriesOptions) ([]Repository, int, error) {
	q := url.Values{"sort": {"-updated_on"}, "pagelen": {fmt.Sprint(min(opts.Limit, 100))}}
	if opts.Query != "" {
		q.Set("q", opts.Query)
	}
	next := "repositories/" + url.PathEscape(workspace) + "?" + q.Encode()
	var out []Repository
	total := -1
	for next != "" && len(out) < opts.Limit {
		var page struct {
			Values []Repository `json:"values"`
			Size   int          `json:"size"`
			Next   string       `json:"next"`
		}
		if err := c.REST(ctx, http.MethodGet, next, nil, &page); err != nil {
			return nil, 0, err
		}
		if total < 0 {
			total = page.Size
		}
		for i := range page.Values {
			if opts.Keep == nil || opts.Keep(&page.Values[i]) {
				out = append(out, page.Values[i])
				if len(out) == opts.Limit {
					break
				}
			}
		}
		next = page.Next
	}
	return out, max(total, 0), nil
}

// CreateRepository creates workspace/slug from body (Bitbucket's shape).
func (c *Client) CreateRepository(ctx context.Context, workspace, slug string, body map[string]any) (*Repository, error) {
	var r Repository
	_, _, err := c.send(ctx, http.MethodPost, repoPath(workspace, slug), body, &r)
	return &r, err
}

// UpdateRepository PUTs body to workspace/slug.
func (c *Client) UpdateRepository(ctx context.Context, workspace, slug string, body map[string]any) (*Repository, error) {
	var r Repository
	_, _, err := c.send(ctx, http.MethodPut, repoPath(workspace, slug), body, &r)
	return &r, err
}

func (c *Client) DeleteRepository(ctx context.Context, workspace, slug string) error {
	_, _, err := c.send(ctx, http.MethodDelete, repoPath(workspace, slug), nil, nil)
	return err
}

// ForkRepository forks workspace/slug; body sets the target workspace and name.
func (c *Client) ForkRepository(ctx context.Context, workspace, slug string, body map[string]any) (*Repository, error) {
	var r Repository
	_, _, err := c.send(ctx, http.MethodPost, repoPath(workspace, slug)+"/forks", body, &r)
	return &r, err
}

type Project struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

func (c *Client) Projects(ctx context.Context, workspace string) ([]Project, error) {
	var out []Project
	err := c.Paginate(ctx, "workspaces/"+url.PathEscape(workspace)+"/projects?pagelen=100", func(values json.RawMessage) (bool, error) {
		var page []Project
		if err := json.Unmarshal(values, &page); err != nil {
			return false, err
		}
		out = append(out, page...)
		return true, nil
	})
	return out, err
}
