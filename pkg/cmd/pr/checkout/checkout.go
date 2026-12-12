// Package checkout is `bb pr checkout`.
package checkout

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/internal/git"
	"github.com/adegoodyer/bb/pkg/cmd/pr/shared"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/iostreams"
	"github.com/spf13/cobra"
)

type Options struct {
	IO         *iostreams.IOStreams
	HttpClient func() (*http.Client, error)
	Config     func() (*config.Config, error)
	BaseRepo   func() (bbrepo.Repo, error)
	GitClient  *git.Client

	Selector          string
	Branch            string
	Detach            bool
	Force             bool
	RecurseSubmodules bool
}

func NewCmdCheckout(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{IO: f.IOStreams, HttpClient: f.HttpClient, Config: f.Config, BaseRepo: f.BaseRepo, GitClient: f.GitClient}
	cmd := &cobra.Command{
		Use:     "checkout [<number> | <url> | <branch>]",
		Aliases: []string{"co"},
		Short:   "Check out a pull request in git",
		Long: heredoc.Doc(`
			Check out a pull request in git.

			Pull requests from forks are fetched from the fork's URL, and the local branch is
			set up so that ` + "`git pull`" + ` fetches new commits from the fork.
		`),
		Example: heredoc.Doc(`
			# Check out a PR by number
			$ bb pr checkout 32

			# Check out a specific PR into a branch of your choice
			$ bb pr checkout 32 --branch review-32
		`),
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: shared.CompletePRs(f),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				opts.Selector = args[0]
			}
			if err := cmdutil.MutuallyExclusive("specify only one of `--branch` or `--detach`", opts.Branch != "", opts.Detach); err != nil {
				return err
			}
			if runF != nil {
				return runF(opts)
			}
			return checkoutRun(cmd.Context(), opts)
		},
	}
	cmd.Flags().StringVarP(&opts.Branch, "branch", "b", "", "Local branch name to use (default [the name of the head branch])")
	cmd.Flags().BoolVar(&opts.Detach, "detach", false, "Checkout PR with a detached HEAD")
	cmd.Flags().BoolVarP(&opts.Force, "force", "f", false, "Reset the existing local branch to the latest state of the pull request")
	cmd.Flags().BoolVar(&opts.RecurseSubmodules, "recurse-submodules", false, "Update all submodules after checkout")
	return cmd
}

func checkoutRun(ctx context.Context, opts *Options) error {
	httpClient, err := opts.HttpClient()
	if err != nil {
		return err
	}
	client := bitbucket.NewClient(httpClient)
	pr, baseRepo, err := shared.FindPullRequest(ctx, shared.FindOptions{
		Arg: opts.Selector, BaseRepo: opts.BaseRepo, GitClient: opts.GitClient, Client: client,
	})
	if err != nil {
		return err
	}
	headRepo, err := bbrepo.FromFullName(pr.HeadRepoFullName(), "")
	if err != nil {
		return err
	}
	head := pr.Source.Branch.Name

	remotes, err := cmdutil.BitbucketRemotes(ctx, opts.GitClient)
	if err != nil {
		return err
	}
	var remote string
	for _, r := range remotes {
		if r.Repo.Equal(headRepo) {
			remote = r.Name
			break
		}
	}

	g := opts.GitClient
	if remote != "" {
		err = checkoutFromRemote(ctx, opts, g, remote, head)
	} else {
		err = checkoutFromURL(ctx, opts, client, baseRepo, headRepo, head)
	}
	if err != nil {
		return err
	}
	if opts.RecurseSubmodules {
		return g.Run(ctx, "submodule", "update", "--init", "--recursive")
	}
	return nil
}

// checkoutFromRemote handles PRs whose source repo is one of the git remotes.
func checkoutFromRemote(ctx context.Context, opts *Options, g *git.Client, remote, head string) error {
	remoteRef := "refs/remotes/" + remote + "/" + head
	if err := g.Run(ctx, "fetch", remote, "+refs/heads/"+head+":"+remoteRef); err != nil {
		return err
	}
	if opts.Detach {
		return g.Run(ctx, "checkout", "--detach", remoteRef)
	}
	local := opts.Branch
	if local == "" {
		local = head
	}
	if !g.HasLocalBranch(ctx, local) {
		return g.Run(ctx, "checkout", "-b", local, "--track", remote+"/"+head)
	}
	return updateExisting(ctx, opts, g, local, remoteRef)
}

// checkoutFromURL handles fork PRs: fetch straight from the fork and set up git pull.
func checkoutFromURL(ctx context.Context, opts *Options, client *bitbucket.Client, baseRepo, headRepo bbrepo.Repo, head string) error {
	cfg, err := opts.Config()
	if err != nil {
		return err
	}
	g := opts.GitClient
	forkURL := headRepo.CloneURL(cfg.Get("git_protocol"))
	if err := g.Run(ctx, "fetch", forkURL, "refs/heads/"+head); err != nil {
		return err
	}
	if opts.Detach {
		return g.Run(ctx, "checkout", "--detach", "FETCH_HEAD")
	}
	local := opts.Branch
	if local == "" {
		local = head
		repo, err := client.GetRepository(ctx, baseRepo.Workspace, baseRepo.Name)
		if err == nil && strings.EqualFold(head, repo.DefaultBranch()) {
			local = headRepo.Workspace + "-" + head
		}
	}
	if g.HasLocalBranch(ctx, local) {
		if err := updateExisting(ctx, opts, g, local, "FETCH_HEAD"); err != nil {
			return err
		}
	} else if err := g.Run(ctx, "checkout", "-b", local, "FETCH_HEAD"); err != nil {
		return err
	}
	if err := g.SetConfig(ctx, fmt.Sprintf("branch.%s.remote", local), forkURL); err != nil {
		return err
	}
	return g.SetConfig(ctx, fmt.Sprintf("branch.%s.merge", local), "refs/heads/"+head)
}

// updateExisting switches to local and fast-forwards it (or resets it with --force).
func updateExisting(ctx context.Context, opts *Options, g *git.Client, local, target string) error {
	if err := g.Run(ctx, "checkout", local); err != nil {
		return err
	}
	if opts.Force {
		return g.Run(ctx, "reset", "--hard", target)
	}
	return g.Run(ctx, "merge", "--ff-only", target)
}
