package shared

import (
	"context"
	"net/http"

	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/internal/git"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/iostreams"
)

// Deps are what most pr subcommands need to find a PR.
type Deps struct {
	IO         *iostreams.IOStreams
	HttpClient func() (*http.Client, error)
	BaseRepo   func() (bbrepo.Repo, error)
	GitClient  *git.Client
}

func NewDeps(f *cmdutil.Factory) Deps {
	return Deps{IO: f.IOStreams, HttpClient: f.HttpClient, BaseRepo: f.BaseRepo, GitClient: f.GitClient}
}

// Find returns an API client and the PR selected by arg.
func (d Deps) Find(ctx context.Context, arg string) (*bitbucket.Client, *bitbucket.PullRequest, bbrepo.Repo, error) {
	httpClient, err := d.HttpClient()
	if err != nil {
		return nil, nil, bbrepo.Repo{}, err
	}
	client := bitbucket.NewClient(httpClient)
	pr, repo, err := FindPullRequest(ctx, FindOptions{Arg: arg, BaseRepo: d.BaseRepo, GitClient: d.GitClient, Client: client})
	return client, pr, repo, err
}

// Ref is "workspace/repo#N" for messages.
func Ref(repo bbrepo.Repo, pr *bitbucket.PullRequest) string {
	return repo.FullName() + "#" + itoa(pr.ID)
}
