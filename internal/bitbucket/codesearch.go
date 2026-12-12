package bitbucket

import (
	"context"
	"net/http"
	"net/url"
	"strings"
)

type CodeSearchFile struct {
	Path     string `json:"path"`
	Name     string `json:"name"`
	Language string `json:"language"`
	URL      string `json:"url"`
	Version  string `json:"version"`
	Chunks   []struct {
		SourceCode string `json:"source_code"`
		LineRange  struct {
			Start int `json:"start"`
			End   int `json:"end"`
		} `json:"line_range"`
		MatchedLineNumbers []int `json:"matched_line_numbers"`
	} `json:"matched_chunks"`
}

// Repo is "workspace/slug", taken from the file's URL.
func (f *CodeSearchFile) Repo() string {
	u, err := url.Parse(f.URL)
	if err != nil {
		return ""
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 2 {
		return ""
	}
	return parts[0] + "/" + parts[1]
}

// MatchedLines returns (line number, text) for each matched line, or each chunk's
// first line when the API marks no whole-word matches.
func (f *CodeSearchFile) MatchedLines() [][2]any {
	var out [][2]any
	for _, c := range f.Chunks {
		lines := strings.Split(strings.TrimRight(c.SourceCode, "\n"), "\n")
		wanted := c.MatchedLineNumbers
		if len(wanted) == 0 {
			wanted = []int{c.LineRange.Start}
		}
		for _, n := range wanted {
			if i := n - c.LineRange.Start; i >= 0 && i < len(lines) {
				out = append(out, [2]any{n, lines[i]})
			}
		}
	}
	return out
}

// CodeSearch runs a lexical search in a workspace, following the cursor until limit
// files are found. filters is Bitbucket's filter tree (nil for none).
func (c *Client) CodeSearch(ctx context.Context, workspace, term string, filters any, limit int) ([]CodeSearchFile, int, error) {
	query := map[string]any{"search_term": term}
	if filters != nil {
		query["filters"] = filters
	}
	var out []CodeSearchFile
	total := 0
	requestID, cursor := "", ""
	for len(out) < limit {
		body := map[string]any{"query": query, "config": map[string]any{"max_results": min(limit-len(out), 100)}}
		if cursor != "" {
			body["request_id"] = requestID
			body["pagination"] = map[string]any{"next_cursor": cursor}
		}
		var page struct {
			ID         string           `json:"id"`
			Files      []CodeSearchFile `json:"matched_files"`
			Pagination struct {
				NextCursor string `json:"next_cursor"`
				HasMore    bool   `json:"has_more"`
			} `json:"pagination"`
			Metadata struct {
				TotalCount int `json:"total_count"`
			} `json:"metadata"`
		}
		if _, _, err := c.send(ctx, http.MethodPost, "workspaces/"+url.PathEscape(workspace)+"/codesearch", body, &page); err != nil {
			return nil, 0, err
		}
		if requestID == "" {
			requestID, total = page.ID, page.Metadata.TotalCount
		}
		out = append(out, page.Files...)
		if !page.Pagination.HasMore || page.Pagination.NextCursor == "" {
			break
		}
		cursor = page.Pagination.NextCursor
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, total, nil
}
