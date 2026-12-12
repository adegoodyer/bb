package shared

import (
	"context"
	"errors"
	"fmt"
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
	Arg       string
	BaseRepo  func() (bbrepo.Repo, error)
	GitClient *git.Client
	Client    *bitbucket.Client
}

func FindPullRequest(ctx context.Context, opts FindOptions) (*bitbucket.PullRequest, bbrepo.Repo, error) {
	arg := strings.TrimPrefix(opts.Arg, "#")

	if bbrepo.IsURL(arg) {
		u, err := url.Parse(arg)
		if err != nil || !bbrepo.IsBitbucketHost(u.Hostname()) {
			return nil, bbrepo.Repo{}, fmt.Errorf("invalid pull request URL: %s", opts.Arg)
		}
		m := prURLRE.FindStringSubmatch(u.Path)
		if m == nil {
			return nil, bbrepo.Repo{}, fmt.Errorf("invalid pull request URL: %s", opts.Arg)
		}
		repo := bbrepo.New(m[1], m[2])
		id, _ := strconv.Atoi(m[3])
		pr, err := opts.Client.GetPullRequest(ctx, repo.Workspace, repo.Name, id)
		return pr, repo, err
	}

	repo, err := opts.BaseRepo()
	if err != nil {
		return nil, bbrepo.Repo{}, err
	}
	if id, err := strconv.Atoi(arg); err == nil && id > 0 {
		pr, err := opts.Client.GetPullRequest(ctx, repo.Workspace, repo.Name, id)
		return pr, repo, err
	}

	branch := arg
	if branch == "" {
		branch, err = opts.GitClient.CurrentBranch(ctx)
		if errors.Is(err, git.ErrNotARepo) {
			return nil, repo, errors.New("could not determine the current branch: not a git repository; pass a pull request number, URL or branch")
		}
		if err != nil {
			return nil, repo, err
		}
	}
	// Prefer an open PR for the branch, then the most recent in any state.
	for _, q := range []string{
		fmt.Sprintf(`source.branch.name = %q AND state = "OPEN"`, branch),
		fmt.Sprintf(`source.branch.name = %q`, branch),
	} {
		prs, _, err := opts.Client.ListPullRequests(ctx, repo.Workspace, repo.Name, q, 1)
		if err != nil {
			return nil, repo, err
		}
		if len(prs) > 0 {
			// List results omit reviewers and participants, so fetch the full PR.
			pr, err := opts.Client.GetPullRequest(ctx, repo.Workspace, repo.Name, prs[0].ID)
			return pr, repo, err
		}
	}
	return nil, repo, fmt.Errorf("no pull requests found for branch %q", branch)
}
