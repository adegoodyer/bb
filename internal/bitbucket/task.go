package bitbucket

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Task is a to-do on a pull request.
type Task struct {
	ID      int    `json:"id"`
	State   string `json:"state"` // UNRESOLVED or RESOLVED
	Content struct {
		Raw string `json:"raw"`
	} `json:"content"`
	Creator    Account    `json:"creator"`
	CreatedOn  time.Time  `json:"created_on"`
	ResolvedOn *time.Time `json:"resolved_on"`
	ResolvedBy *Account   `json:"resolved_by"`
	Links      struct {
		HTML struct {
			Href string `json:"href"`
		} `json:"html"`
	} `json:"links"`
}

func (t *Task) Resolved() bool { return t.State == "RESOLVED" }

// TaskFields are the `--json` fields for tasks.
var TaskFields = []string{"body", "createdAt", "creator", "id", "resolvedAt", "resolvedBy", "state", "url"}

func (t Task) ExportData(fields []string) map[string]any {
	data := map[string]any{}
	for _, f := range fields {
		switch f {
		case "body":
			data[f] = t.Content.Raw
		case "createdAt":
			data[f] = ghTime(t.CreatedOn)
		case "creator":
			data[f] = exportAccount(t.Creator)
		case "id":
			data[f] = t.ID
		case "resolvedAt":
			data[f] = nil
			if t.ResolvedOn != nil {
				data[f] = ghTime(*t.ResolvedOn)
			}
		case "resolvedBy":
			data[f] = nil
			if t.ResolvedBy != nil {
				data[f] = exportAccount(*t.ResolvedBy)
			}
		case "state":
			data[f] = t.State
		case "url":
			data[f] = t.Links.HTML.Href
		}
	}
	return data
}

// ListTasks lists a pull request's tasks, oldest first.
func (c *Client) ListTasks(ctx context.Context, workspace, slug string, id int) ([]Task, error) {
	var out []Task
	err := c.Paginate(ctx, prItemPath(workspace, slug, id, "/tasks?pagelen=100&sort=created_on"), func(values json.RawMessage) (bool, error) {
		var page []Task
		if err := json.Unmarshal(values, &page); err != nil {
			return false, err
		}
		out = append(out, page...)
		return true, nil
	})
	return out, err
}

func (c *Client) CreateTask(ctx context.Context, workspace, slug string, id int, body string) (*Task, error) {
	var t Task
	_, _, err := c.send(ctx, http.MethodPost, prItemPath(workspace, slug, id, "/tasks"), map[string]any{"content": map[string]any{"raw": body}}, &t)
	return &t, err
}

func (c *Client) SetTaskResolved(ctx context.Context, workspace, slug string, id, taskID int, resolved bool) error {
	state := "UNRESOLVED"
	if resolved {
		state = "RESOLVED"
	}
	_, _, err := c.send(ctx, http.MethodPut, prItemPath(workspace, slug, id, fmt.Sprintf("/tasks/%d", taskID)), map[string]any{"state": state}, nil)
	return err
}

func (c *Client) DeleteTask(ctx context.Context, workspace, slug string, id, taskID int) error {
	_, _, err := c.send(ctx, http.MethodDelete, prItemPath(workspace, slug, id, fmt.Sprintf("/tasks/%d", taskID)), nil, nil)
	return err
}
