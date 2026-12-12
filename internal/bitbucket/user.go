package bitbucket

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

type User struct {
	UUID        string `json:"uuid"`
	AccountID   string `json:"account_id"`
	Nickname    string `json:"nickname"`
	DisplayName string `json:"display_name"`
}

func (c *Client) CurrentUser(ctx context.Context) (*User, error) {
	var u User
	if err := c.REST(ctx, http.MethodGet, "user", nil, &u); err != nil {
		return nil, err
	}
	return &u, nil
}

type Workspace struct {
	UUID string `json:"uuid"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

// UserWorkspaces lists the workspaces the current user can access.
func (c *Client) UserWorkspaces(ctx context.Context) ([]Workspace, error) {
	var out []Workspace
	q := url.Values{"pagelen": {"100"}}
	err := c.Paginate(ctx, "user/workspaces?"+q.Encode(), func(values json.RawMessage) (bool, error) {
		var page []struct {
			Workspace Workspace `json:"workspace"`
		}
		if err := json.Unmarshal(values, &page); err != nil {
			return false, err
		}
		for _, p := range page {
			out = append(out, p.Workspace)
		}
		return true, nil
	})
	return out, err
}
