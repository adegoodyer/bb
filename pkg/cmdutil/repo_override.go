package cmdutil

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/git"
	"github.com/spf13/cobra"
)

// EnableRepoOverride adds -R/--repo to cmd and its subcommands.
func EnableRepoOverride(cmd *cobra.Command, f *Factory) {
	cmd.PersistentFlags().StringP("repo", "R", "", "Select another repository using the `[WORKSPACE/]REPO` format")
	_ = cmd.RegisterFlagCompletionFunc("repo", CompleteRepos(f))
	prev := cmd.PersistentPreRunE
	cmd.PersistentPreRunE = func(c *cobra.Command, args []string) error {
		if prev != nil {
			if err := prev(c, args); err != nil {
				return err
			}
		}
		f.RepoOverride, _ = c.Flags().GetString("repo")
		return nil
	}
}

var errNoDefaultRepo = errors.New("X No default remote repository has been set. To learn more about the default repository, run: bb repo set-default --help") //nolint:staticcheck // user-facing, worded as gh

// ResolveBaseRepo implements the order -R, BB_REPO, then bitbucket.org git remotes,
// preferring one marked bb-resolved and prompting (or failing) when several match.
func ResolveBaseRepo(f *Factory) (bbrepo.Repo, error) {
	defaultWorkspace := ""
	if cfg, err := f.Config(); err == nil {
		defaultWorkspace = cfg.Get("default_workspace")
	}
	for _, override := range []string{f.RepoOverride, os.Getenv("BB_REPO")} {
		if override != "" {
			return bbrepo.FromFullName(override, defaultWorkspace)
		}
	}

	ctx := context.Background()
	remotes, err := BitbucketRemotes(ctx, f.GitClient)
	if errors.Is(err, git.ErrNotARepo) {
		return bbrepo.Repo{}, errors.New("not a git repository; run bb inside a clone of a Bitbucket repository, or use -R WORKSPACE/REPO")
	}
	if err != nil {
		return bbrepo.Repo{}, err
	}
	if len(remotes) == 0 {
		return bbrepo.Repo{}, errors.New("none of the git remotes configured for this repository point to bitbucket.org; use -R WORKSPACE/REPO")
	}
	for _, r := range remotes {
		if r.Resolved == "base" {
			return r.Repo, nil
		}
	}
	repos := DistinctRepos(remotes)
	if len(repos) == 1 {
		return repos[0], nil
	}
	if !f.IOStreams.CanPrompt() {
		return bbrepo.Repo{}, errNoDefaultRepo
	}

	names := make([]string, len(repos))
	for i, r := range repos {
		names[i] = r.FullName()
	}
	i, err := f.Prompter.Select("Which should be the base repository (used for e.g. querying pull requests) for this directory?", names[0], names)
	if err != nil {
		return bbrepo.Repo{}, err
	}
	chosen := repos[i]
	if err := SetDefaultRepo(ctx, f.GitClient, remotes, chosen); err != nil {
		return bbrepo.Repo{}, err
	}
	return chosen, nil
}

// BitbucketRemote is a git remote pointing at a bitbucket.org repository.
type BitbucketRemote struct {
	git.Remote
	Repo bbrepo.Repo
}

// BitbucketRemotes returns the remotes whose fetch URL is on bitbucket.org, in priority order.
func BitbucketRemotes(ctx context.Context, client *git.Client) ([]BitbucketRemote, error) {
	all, err := client.Remotes(ctx)
	if err != nil {
		return nil, err
	}
	var out []BitbucketRemote
	for _, r := range all {
		// The stored URL wins; the rewritten one covers insteadOf shorthands.
		for _, candidate := range []string{r.RawURL, r.FetchURL} {
			if repo, ok := repoFromURL(candidate); ok {
				out = append(out, BitbucketRemote{Remote: r, Repo: repo})
				break
			}
		}
	}
	return out, nil
}

func DistinctRepos(remotes []BitbucketRemote) []bbrepo.Repo {
	var repos []bbrepo.Repo
	for _, r := range remotes {
		dup := false
		for _, seen := range repos {
			if seen.Equal(r.Repo) {
				dup = true
				break
			}
		}
		if !dup {
			repos = append(repos, r.Repo)
		}
	}
	return repos
}

// SetDefaultRepo marks the first remote for repo as bb-resolved=base and clears the others.
func SetDefaultRepo(ctx context.Context, client *git.Client, remotes []BitbucketRemote, repo bbrepo.Repo) error {
	set := false
	for _, r := range remotes {
		switch {
		case !set && r.Repo.Equal(repo):
			if err := client.SetRemoteResolution(ctx, r.Name, "base"); err != nil {
				return err
			}
			set = true
		case r.Resolved != "":
			if err := client.UnsetRemoteResolution(ctx, r.Name); err != nil {
				return err
			}
		}
	}
	if !set {
		return fmt.Errorf("%s does not correspond to any git remotes", repo.FullName())
	}
	return nil
}

func repoFromURL(raw string) (bbrepo.Repo, bool) {
	if raw == "" {
		return bbrepo.Repo{}, false
	}
	u, err := bbrepo.ParseURL(raw)
	if err != nil {
		return bbrepo.Repo{}, false
	}
	repo, err := bbrepo.FromURL(u)
	return repo, err == nil
}
