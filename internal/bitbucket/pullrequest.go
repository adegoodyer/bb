package bitbucket

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Account struct {
	UUID        string `json:"uuid"`
	AccountID   string `json:"account_id"`
	Nickname    string `json:"nickname"`
	DisplayName string `json:"display_name"`
}

type PREndpoint struct {
	Branch struct {
		Name string `json:"name"`
	} `json:"branch"`
	Commit *struct {
		Hash string `json:"hash"`
	} `json:"commit"`
	Repository *struct {
		FullName string `json:"full_name"`
		UUID     string `json:"uuid"`
	} `json:"repository"`
}

type Participant struct {
	User     Account `json:"user"`
	Role     string  `json:"role"`
	Approved bool    `json:"approved"`
	State    *string `json:"state"`
}

type PullRequest struct {
	ID                int           `json:"id"`
	Title             string        `json:"title"`
	Description       string        `json:"description"`
	State             string        `json:"state"`
	Draft             bool          `json:"draft"`
	Queued            bool          `json:"queued"`
	CreatedOn         time.Time     `json:"created_on"`
	UpdatedOn         time.Time     `json:"updated_on"`
	CloseSourceBranch bool          `json:"close_source_branch"`
	CommentCount      int           `json:"comment_count"`
	TaskCount         int           `json:"task_count"`
	Author            Account       `json:"author"`
	Source            PREndpoint    `json:"source"`
	Destination       PREndpoint    `json:"destination"`
	Reviewers         []Account     `json:"reviewers"`
	Participants      []Participant `json:"participants"`
	MergeCommit       *struct {
		Hash string `json:"hash"`
	} `json:"merge_commit"`
	Links struct {
		HTML struct {
			Href string `json:"href"`
		} `json:"html"`
	} `json:"links"`

	// Filled only when a command needs them (extra API calls).
	Diffstat *DiffstatSummary `json:"-"`
	Comments []Comment        `json:"-"`
}

// GHState maps Bitbucket's states onto gh's: DECLINED and SUPERSEDED become CLOSED.
func (pr *PullRequest) GHState() string {
	switch pr.State {
	case "OPEN", "MERGED":
		return pr.State
	}
	return "CLOSED"
}

// HeadRepoFullName is the source repository, falling back to the destination.
func (pr *PullRequest) HeadRepoFullName() string {
	if pr.Source.Repository != nil {
		return pr.Source.Repository.FullName
	}
	return pr.BaseRepoFullName()
}

func (pr *PullRequest) BaseRepoFullName() string {
	if pr.Destination.Repository != nil {
		return pr.Destination.Repository.FullName
	}
	return ""
}

// IsCrossRepository reports whether the PR comes from a fork.
func (pr *PullRequest) IsCrossRepository() bool {
	return !strings.EqualFold(pr.HeadRepoFullName(), pr.BaseRepoFullName())
}

// ReviewDecision follows gh: CHANGES_REQUESTED, APPROVED, REVIEW_REQUIRED or "".
func (pr *PullRequest) ReviewDecision() string {
	approved := false
	for _, p := range pr.Participants {
		if p.State != nil && *p.State == "changes_requested" {
			return "CHANGES_REQUESTED"
		}
		if p.Approved {
			approved = true
		}
	}
	switch {
	case approved:
		return "APPROVED"
	case len(pr.Reviewers) > 0:
		return "REVIEW_REQUIRED"
	}
	return ""
}

func prPath(workspace, slug string) string {
	return "repositories/" + url.PathEscape(workspace) + "/" + url.PathEscape(slug) + "/pullrequests"
}

func (c *Client) GetPullRequest(ctx context.Context, workspace, slug string, id int) (*PullRequest, error) {
	var pr PullRequest
	if err := c.REST(ctx, http.MethodGet, fmt.Sprintf("%s/%d", prPath(workspace, slug), id), nil, &pr); err != nil {
		return nil, err
	}
	return &pr, nil
}

// ListPullRequests returns up to limit PRs matching the BBQL query, newest first,
// and the server's total count.
func (c *Client) ListPullRequests(ctx context.Context, workspace, slug, query string, limit int) ([]PullRequest, int, error) {
	q := url.Values{"pagelen": {fmt.Sprint(min(limit, 50))}, "sort": {"-created_on"}}
	if query != "" {
		q.Set("q", query)
	}
	next := prPath(workspace, slug) + "?" + q.Encode()
	var out []PullRequest
	total := -1
	for next != "" && len(out) < limit {
		var page struct {
			Values []PullRequest `json:"values"`
			Size   int           `json:"size"`
			Next   string        `json:"next"`
		}
		if err := c.REST(ctx, http.MethodGet, next, nil, &page); err != nil {
			return nil, 0, err
		}
		if total < 0 {
			total = page.Size
		}
		out = append(out, page.Values...)
		next = page.Next
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, max(total, 0), nil
}

// CreatePullRequest posts body (already in Bitbucket's shape).
func (c *Client) CreatePullRequest(ctx context.Context, workspace, slug string, body map[string]any) (*PullRequest, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	var pr PullRequest
	if err := c.REST(ctx, http.MethodPost, prPath(workspace, slug), strings.NewReader(string(b)), &pr); err != nil {
		return nil, err
	}
	return &pr, nil
}

type DiffstatSummary struct {
	Additions int
	Deletions int
	Files     []string
}

// Diffstat sums lines added/removed and lists changed paths across all pages.
func (c *Client) Diffstat(ctx context.Context, workspace, slug string, id int) (*DiffstatSummary, error) {
	s := &DiffstatSummary{}
	err := c.Paginate(ctx, fmt.Sprintf("%s/%d/diffstat?pagelen=500", prPath(workspace, slug), id), func(values json.RawMessage) (bool, error) {
		var entries []struct {
			LinesAdded   int `json:"lines_added"`
			LinesRemoved int `json:"lines_removed"`
			New          *struct {
				Path string `json:"path"`
			} `json:"new"`
			Old *struct {
				Path string `json:"path"`
			} `json:"old"`
		}
		if err := json.Unmarshal(values, &entries); err != nil {
			return false, err
		}
		for _, e := range entries {
			s.Additions += e.LinesAdded
			s.Deletions += e.LinesRemoved
			switch {
			case e.New != nil:
				s.Files = append(s.Files, e.New.Path)
			case e.Old != nil:
				s.Files = append(s.Files, e.Old.Path)
			}
		}
		return true, nil
	})
	return s, err
}

type Comment struct {
	ID    int `json:"id"`
	Links struct {
		HTML struct {
			Href string `json:"href"`
		} `json:"html"`
	} `json:"links"`
	CreatedOn time.Time `json:"created_on"`
	User      Account   `json:"user"`
	Deleted   bool      `json:"deleted"`
	Content   struct {
		Raw string `json:"raw"`
	} `json:"content"`
	Inline *struct {
		Path string `json:"path"`
		To   *int   `json:"to"`
		From *int   `json:"from"`
	} `json:"inline"`
}

// Line is the commented line number for inline comments (new side, else old side).
func (cm *Comment) Line() int {
	if cm.Inline == nil {
		return 0
	}
	if cm.Inline.To != nil {
		return *cm.Inline.To
	}
	if cm.Inline.From != nil {
		return *cm.Inline.From
	}
	return 0
}

func (c *Client) Comments(ctx context.Context, workspace, slug string, id int) ([]Comment, error) {
	var out []Comment
	err := c.Paginate(ctx, fmt.Sprintf("%s/%d/comments?pagelen=100&sort=created_on", prPath(workspace, slug), id), func(values json.RawMessage) (bool, error) {
		var page []Comment
		if err := json.Unmarshal(values, &page); err != nil {
			return false, err
		}
		for _, cm := range page {
			if !cm.Deleted {
				out = append(out, cm)
			}
		}
		return true, nil
	})
	return out, err
}

type CommitStatus struct {
	State       string    `json:"state"` // SUCCESSFUL, FAILED, INPROGRESS, STOPPED
	Key         string    `json:"key"`
	Name        string    `json:"name"`
	URL         string    `json:"url"`
	Description string    `json:"description"`
	CreatedOn   time.Time `json:"created_on"`
	UpdatedOn   time.Time `json:"updated_on"`
}

func (c *Client) PullRequestStatuses(ctx context.Context, workspace, slug string, id int) ([]CommitStatus, error) {
	var out []CommitStatus
	err := c.Paginate(ctx, fmt.Sprintf("%s/%d/statuses?pagelen=100", prPath(workspace, slug), id), func(values json.RawMessage) (bool, error) {
		var page []CommitStatus
		if err := json.Unmarshal(values, &page); err != nil {
			return false, err
		}
		out = append(out, page...)
		return true, nil
	})
	return out, err
}

// PullRequestDiff returns the raw diff ("diff") or patch ("patch") text.
func (c *Client) PullRequestDiff(ctx context.Context, workspace, slug string, id int, kind string) ([]byte, error) {
	return c.Raw(ctx, fmt.Sprintf("%s/%d/%s", prPath(workspace, slug), id, kind))
}

func (c *Client) WorkspaceMembers(ctx context.Context, workspace string) ([]Account, error) {
	var out []Account
	err := c.Paginate(ctx, "workspaces/"+url.PathEscape(workspace)+"/members?pagelen=100", func(values json.RawMessage) (bool, error) {
		var page []struct {
			User Account `json:"user"`
		}
		if err := json.Unmarshal(values, &page); err != nil {
			return false, err
		}
		for _, m := range page {
			out = append(out, m.User)
		}
		return true, nil
	})
	return out, err
}

func (c *Client) EffectiveDefaultReviewers(ctx context.Context, workspace, slug string) ([]Account, error) {
	var out []Account
	path := "repositories/" + url.PathEscape(workspace) + "/" + url.PathEscape(slug) + "/effective-default-reviewers?pagelen=100"
	err := c.Paginate(ctx, path, func(values json.RawMessage) (bool, error) {
		var page []struct {
			User Account `json:"user"`
		}
		if err := json.Unmarshal(values, &page); err != nil {
			return false, err
		}
		for _, r := range page {
			out = append(out, r.User)
		}
		return true, nil
	})
	return out, err
}

// UserPullRequests lists a user's open pull requests across a workspace.
func (c *Client) UserPullRequests(ctx context.Context, workspace, userUUID string, limit int) ([]PullRequest, error) {
	prs, _, err := c.SearchUserPullRequests(ctx, workspace, userUUID, "", limit, true)
	return prs, err
}

// SearchUserPullRequests lists a user's pull requests across a workspace matching the
// BBQL query, with the server's total. openOnly adds state=OPEN.
func (c *Client) SearchUserPullRequests(ctx context.Context, workspace, userUUID, query string, limit int, openOnly bool) ([]PullRequest, int, error) {
	q := url.Values{"pagelen": {"50"}, "sort": {"-updated_on"}}
	if openOnly {
		q.Set("state", "OPEN")
	}
	if query != "" {
		q.Set("q", query)
	}
	next := fmt.Sprintf("workspaces/%s/pullrequests/%s?%s", url.PathEscape(workspace), url.PathEscape(userUUID), q.Encode())
	var out []PullRequest
	total := -1
	for next != "" && len(out) < limit {
		var page struct {
			Values []PullRequest `json:"values"`
			Size   int           `json:"size"`
			Next   string        `json:"next"`
		}
		if err := c.REST(ctx, http.MethodGet, next, nil, &page); err != nil {
			return nil, 0, err
		}
		if total < 0 {
			total = page.Size
		}
		out = append(out, page.Values...)
		next = page.Next
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, max(total, 0), nil
}
