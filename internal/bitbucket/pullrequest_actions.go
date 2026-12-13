package bitbucket

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// send performs a JSON request and returns the response status and Location header.
// Non-2xx responses become *HTTPError.
func (c *Client) send(ctx context.Context, method, path string, body any, out any) (int, string, error) {
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return 0, "", err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.URL(path), r)
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := c.http.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode >= 300 {
		return res.StatusCode, "", HandleHTTPError(res)
	}
	if out != nil && res.StatusCode != http.StatusNoContent {
		b, err := io.ReadAll(res.Body)
		if err != nil {
			return res.StatusCode, "", err
		}
		if len(bytes.TrimSpace(b)) > 0 {
			if err := json.Unmarshal(b, out); err != nil {
				return res.StatusCode, "", err
			}
		}
	}
	return res.StatusCode, res.Header.Get("Location"), nil
}

func prItemPath(workspace, slug string, id int, suffix string) string {
	return fmt.Sprintf("%s/%d%s", prPath(workspace, slug), id, suffix)
}

// MergeResult is the outcome of a merge: merged now, or queued.
type MergeResult struct {
	PullRequest *PullRequest
	Queued      bool
}

// MergePollInterval is how often a pending merge task is polled.
var MergePollInterval = time.Second

// MergePullRequest merges, polling the task-status URL when Bitbucket answers 202.
func (c *Client) MergePullRequest(ctx context.Context, workspace, slug string, id int, params map[string]any) (*MergeResult, error) {
	var pr PullRequest
	status, location, err := c.send(ctx, http.MethodPost, prItemPath(workspace, slug, id, "/merge"), params, &pr)
	if err != nil {
		return nil, err
	}
	if status != http.StatusAccepted {
		return &MergeResult{PullRequest: &pr}, nil
	}
	if location == "" {
		return nil, errors.New("merge accepted but Bitbucket returned no task-status URL")
	}
	for {
		var task struct {
			TaskStatus  string          `json:"task_status"`
			MergeResult *PullRequest    `json:"merge_result"`
			Queued      json.RawMessage `json:"queued_pullrequest"`
		}
		if _, _, err := c.send(ctx, http.MethodGet, location, nil, &task); err != nil {
			return nil, err
		}
		switch {
		case task.TaskStatus == "SUCCESS" && task.MergeResult != nil:
			return &MergeResult{PullRequest: task.MergeResult}, nil
		case len(task.Queued) > 0 && string(task.Queued) != "null":
			return &MergeResult{Queued: true}, nil
		case task.TaskStatus != "PENDING":
			return nil, fmt.Errorf("merge failed: task status %s", task.TaskStatus)
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(MergePollInterval):
		}
	}
}

func (c *Client) DeclinePullRequest(ctx context.Context, workspace, slug string, id int) error {
	_, _, err := c.send(ctx, http.MethodPost, prItemPath(workspace, slug, id, "/decline"), map[string]any{}, nil)
	return err
}

// SetReview posts or deletes an approval ("approve") or change request ("request-changes").
func (c *Client) SetReview(ctx context.Context, workspace, slug string, id int, kind string, undo bool) error {
	method := http.MethodPost
	if undo {
		method = http.MethodDelete
	}
	_, _, err := c.send(ctx, method, prItemPath(workspace, slug, id, "/"+kind), nil, nil)
	return err
}

// CreateComment comments on a pull request, or on a file in its diff if inline is
// set. Bitbucket doesn't check that the file and lines exist; see DiffLines.
func (c *Client) CreateComment(ctx context.Context, workspace, slug string, id int, body string, inline *Inline) (*Comment, error) {
	fields := map[string]any{"content": map[string]any{"raw": body}}
	if inline != nil {
		fields["inline"] = inline
	}
	var cm Comment
	_, _, err := c.send(ctx, http.MethodPost, prItemPath(workspace, slug, id, "/comments"), fields, &cm)
	return &cm, err
}

func (c *Client) UpdateComment(ctx context.Context, workspace, slug string, id, commentID int, body string) (*Comment, error) {
	var cm Comment
	_, _, err := c.send(ctx, http.MethodPut, prItemPath(workspace, slug, id, fmt.Sprintf("/comments/%d", commentID)), map[string]any{"content": map[string]any{"raw": body}}, &cm)
	return &cm, err
}

func (c *Client) DeleteComment(ctx context.Context, workspace, slug string, id, commentID int) error {
	_, _, err := c.send(ctx, http.MethodDelete, prItemPath(workspace, slug, id, fmt.Sprintf("/comments/%d", commentID)), nil, nil)
	return err
}

// UpdatePullRequest PUTs the given fields (Bitbucket's shape) and returns the updated PR.
func (c *Client) UpdatePullRequest(ctx context.Context, workspace, slug string, id int, body map[string]any) (*PullRequest, error) {
	var pr PullRequest
	_, _, err := c.send(ctx, http.MethodPut, prItemPath(workspace, slug, id, ""), body, &pr)
	return &pr, err
}

// MergeabilityCheck is one entry of /mergeability/checks. Bitbucket identifies checks by
// type; "standard_merge_check" entries carry check.kind, requirement and observed.
type MergeabilityCheck struct {
	Type     string `json:"type"`
	Blocking bool   `json:"blocking"`
	Status   string `json:"status"`
	Reason   string `json:"reason"`
	Check    struct {
		Kind string `json:"kind"`
	} `json:"check"`
	Requirement map[string]any `json:"requirement"`
	Observed    map[string]any `json:"observed"`
}

// Describe says why a check blocks merging, e.g. "it needs at least 1 approval (has 0)".
func (c MergeabilityCheck) Describe() string {
	num := func(m map[string]any, k string) int {
		if f, ok := m[k].(float64); ok {
			return int(f)
		}
		return 0
	}
	plural := func(n int, one, many string) string {
		if n == 1 {
			return fmt.Sprintf("%d %s", n, one)
		}
		return fmt.Sprintf("%d %s", n, many)
	}
	switch c.Type {
	case "git_mergeability_check":
		if c.Reason != "" && c.Reason != "conflict" {
			return "it can't be merged by git (" + c.Reason + ")"
		}
		return "it has merge conflicts"
	case "current_user_permission_check":
		return "you don't have permission to merge it"
	case "pullrequest_state_check":
		return "it isn't open"
	case "standard_merge_check":
		r, o := c.Requirement, c.Observed
		switch c.Check.Kind {
		case "minimum_approvals":
			return fmt.Sprintf("it needs at least %s (has %d)", plural(num(r, "minimum_approvals"), "approval", "approvals"), num(o, "approval_count"))
		case "minimum_successful_builds":
			return fmt.Sprintf("it needs at least %s (has %d)", plural(num(r, "minimum_successful_builds"), "successful build", "successful builds"), num(o, "successful_build_count"))
		case "no_changes_requested":
			return "changes have been requested"
		case "failed_builds":
			return "it has " + plural(num(o, "failed_build_count"), "failed build", "failed builds")
		case "in_progress_builds":
			return "it has " + plural(num(o, "in_progress_build_count"), "build", "builds") + " in progress"
		case "resolved_tasks":
			return "it has " + plural(num(o, "unresolved_task_count"), "unresolved task", "unresolved tasks")
		case "":
			return c.Type
		}
		return strings.ReplaceAll(c.Check.Kind, "_", " ")
	}
	return strings.ReplaceAll(c.Type, "_", " ")
}

func (c *Client) MergeabilityChecks(ctx context.Context, workspace, slug string, id int) ([]MergeabilityCheck, error) {
	var out []MergeabilityCheck
	err := c.Paginate(ctx, prItemPath(workspace, slug, id, "/mergeability/checks?pagelen=100"), func(values json.RawMessage) (bool, error) {
		var page []MergeabilityCheck
		if err := json.Unmarshal(values, &page); err != nil {
			return false, err
		}
		out = append(out, page...)
		return true, nil
	})
	return out, err
}

type Branch struct {
	Name                 string   `json:"name"`
	MergeStrategies      []string `json:"merge_strategies"`
	DefaultMergeStrategy string   `json:"default_merge_strategy"`
}

func repoPath(workspace, slug string) string {
	return "repositories/" + url.PathEscape(workspace) + "/" + url.PathEscape(slug)
}

func (c *Client) GetBranch(ctx context.Context, workspace, slug, name string) (*Branch, error) {
	var b Branch
	_, _, err := c.send(ctx, http.MethodGet, repoPath(workspace, slug)+"/refs/branches/"+url.PathEscape(name), nil, &b)
	return &b, err
}

func (c *Client) DeleteBranch(ctx context.Context, workspace, slug, name string) error {
	_, _, err := c.send(ctx, http.MethodDelete, repoPath(workspace, slug)+"/refs/branches/"+url.PathEscape(name), nil, nil)
	return err
}

type MergeQueue struct {
	UUID   string `json:"uuid"`
	Branch struct {
		Name string `json:"name"`
	} `json:"branch"`
}

func (c *Client) MergeQueues(ctx context.Context, workspace, slug string) ([]MergeQueue, error) {
	var out []MergeQueue
	err := c.Paginate(ctx, repoPath(workspace, slug)+"/merge-queues?pagelen=100", func(values json.RawMessage) (bool, error) {
		var page []MergeQueue
		if err := json.Unmarshal(values, &page); err != nil {
			return false, err
		}
		out = append(out, page...)
		return true, nil
	})
	return out, err
}

func (c *Client) Dequeue(ctx context.Context, workspace, slug, queueUUID string, id int) error {
	_, _, err := c.send(ctx, http.MethodDelete, fmt.Sprintf("%s/merge-queues/%s/queue/%d", repoPath(workspace, slug), url.PathEscape(queueUUID), id), nil, nil)
	return err
}
