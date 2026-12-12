package bitbucket

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

// Download is a file in a repository's Downloads.
type Download struct {
	Name      string    `json:"name"`
	Size      int64     `json:"size"`
	Downloads int       `json:"downloads"`
	CreatedOn time.Time `json:"created_on"`
	User      Account   `json:"user"`
	Links     struct {
		Self struct {
			Href string `json:"href"`
		} `json:"self"`
	} `json:"links"`
}

func downloadsPath(workspace, slug string) string { return repoPath(workspace, slug) + "/downloads" }

func (c *Client) ListDownloads(ctx context.Context, workspace, slug string) ([]Download, error) {
	return listAll[Download](ctx, c, downloadsPath(workspace, slug)+"?pagelen=100")
}

// UploadDownloads uploads files in one multipart request, streaming them from
// disk with an exact Content-Length. Bitbucket replaces files of the same name.
func (c *Client) UploadDownloads(ctx context.Context, workspace, slug string, paths []string) error {
	var segments []io.Reader
	var length int64
	var closers []io.Closer
	defer func() {
		for _, cl := range closers {
			_ = cl.Close()
		}
	}()

	var header bytes.Buffer
	w := multipart.NewWriter(&header)
	takeHeader := func() {
		b := append([]byte(nil), header.Bytes()...)
		header.Reset()
		segments = append(segments, bytes.NewReader(b))
		length += int64(len(b))
	}
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			return err
		}
		closers = append(closers, f)
		info, err := f.Stat()
		if err != nil {
			return err
		}
		if _, err := w.CreateFormFile("files", filepath.Base(p)); err != nil {
			return err
		}
		takeHeader()
		segments = append(segments, f)
		length += info.Size()
	}
	if err := w.Close(); err != nil {
		return err
	}
	takeHeader()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL(downloadsPath(workspace, slug)), io.MultiReader(segments...))
	if err != nil {
		return err
	}
	req.ContentLength = length
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Accept", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode >= 300 {
		return HandleHTTPError(res)
	}
	return nil
}

// OpenDownload returns a download's contents. Bitbucket redirects to file
// storage; the auth transport sends credentials only to Bitbucket itself.
func (c *Client) OpenDownload(ctx context.Context, workspace, slug, name string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL(downloadsPath(workspace, slug)+"/"+url.PathEscape(name)), nil)
	if err != nil {
		return nil, err
	}
	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 300 {
		defer func() { _ = res.Body.Close() }()
		return nil, HandleHTTPError(res)
	}
	return res.Body, nil
}

func (c *Client) DeleteDownload(ctx context.Context, workspace, slug, name string) error {
	_, _, err := c.send(ctx, http.MethodDelete, downloadsPath(workspace, slug)+"/"+url.PathEscape(name), nil, nil)
	return err
}
