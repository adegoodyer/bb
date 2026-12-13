package shared

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/internal/git"
)

var prURLRE = regexp.MustCompile(`^/([^/]+)/([^/]+)/pull-requests/(\d+)`)

// FindOptions locate a PR from `[<number> | <url> | <branch>]`; "" means the current branch.
type FindOptions struct {
	Arg        string
	BaseRepo   func() (bbrepo.Repo, error)
	GitClient  *git.Client
	HttpClient func(workspace string) (*http.Client, error)
}

// FindPullRequest returns the PR, its repository, and an API client for that
// repository's workspace.
func FindPullRequest(ctx context.Context, opts FindOptions) (*bitbucket.Client, *bitbucket.PullRequest, bbrepo.Repo, error) {
	repo, find, err := parseSelector(ctx, opts)
	if err != nil {
		return nil, nil, repo, err
	}
	httpClient, err := opts.HttpClient(repo.Workspace)
	if err != nil {
		return nil, nil, repo, err
	}
	client := bitbucket.NewClient(httpClient)
	pr, err := find(client)
	return client, pr, repo, err
}

type findFunc func(*bitbucket.Client) (*bitbucket.PullRequest, error)

// parseSelector works out which repository the PR is in and how to look it up,
// without sending any requests.
func parseSelector(ctx context.Context, opts FindOptions) (bbrepo.Repo, findFunc, error) {
	arg := strings.TrimPrefix(opts.Arg, "#")
	byID := func(repo bbrepo.Repo, id int) findFunc {
		return func(client *bitbucket.Client) (*bitbucket.PullRequest, error) {
			return client.GetPullRequest(ctx, repo.Workspace, repo.Name, id)
		}
	}

	if bbrepo.IsURL(arg) {
		u, err := url.Parse(arg)
		if err != nil || !bbrepo.IsBitbucketHost(u.Hostname()) {
			return bbrepo.Repo{}, nil, fmt.Errorf("invalid pull request URL: %s", opts.Arg)
		}
		m := prURLRE.FindStringSubmatch(u.Path)
		if m == nil {
			return bbrepo.Repo{}, nil, fmt.Errorf("invalid pull request URL: %s", opts.Arg)
		}
		repo := bbrepo.New(m[1], m[2])
		id, _ := strconv.Atoi(m[3])
		return repo, byID(repo, id), nil
	}

	repo, err := opts.BaseRepo()
	if err != nil {
		return bbrepo.Repo{}, nil, err
	}
	if id, err := strconv.Atoi(arg); err == nil && id > 0 {
		return repo, byID(repo, id), nil
	}

	branch := arg
	if branch == "" {
		branch, err = opts.GitClient.CurrentBranch(ctx)
		if errors.Is(err, git.ErrNotARepo) {
			return repo, nil, errors.New("could not determine the current branch: not a git repository; pass a pull request number, URL or branch")
		}
		if err != nil {
			return repo, nil, err
		}
	}
	return repo, func(client *bitbucket.Client) (*bitbucket.PullRequest, error) {
		return findByBranch(ctx, client, repo, branch)
	}, nil
}

func findByBranch(ctx context.Context, client *bitbucket.Client, repo bbrepo.Repo, branch string) (*bitbucket.PullRequest, error) {
	// Prefer an open PR for the branch, then the most recent in any state.
	for _, q := range []string{
		fmt.Sprintf(`source.branch.name = %q AND state = "OPEN"`, branch),
		fmt.Sprintf(`source.branch.name = %q`, branch),
	} {
		prs, _, err := client.ListPullRequests(ctx, repo.Workspace, repo.Name, q, 1)
		if err != nil {
			return nil, err
		}
		if len(prs) > 0 {
			// List results omit reviewers and participants, so fetch the full PR.
			return client.GetPullRequest(ctx, repo.Workspace, repo.Name, prs[0].ID)
		}
	}
	return nil, fmt.Errorf("no pull requests found for branch %q", branch)
}
