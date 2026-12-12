// Package setdefault is `bb repo set-default`.
package setdefault

import (
	"context"
	"errors"
	"fmt"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/git"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/iostreams"
	"github.com/spf13/cobra"
)

type Options struct {
	IO        *iostreams.IOStreams
	GitClient *git.Client
	Prompter  cmdutil.Prompter

	Repo  string
	View  bool
	Unset bool
}

func NewCmdSetDefault(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{IO: f.IOStreams, GitClient: f.GitClient, Prompter: f.Prompter}
	cmd := &cobra.Command{
		Use:   "set-default [<repository>]",
		Short: "Configure default repository for this directory",
		Long: heredoc.Doc(`
			This command sets the default remote repository to use when querying the
			Bitbucket API for the locally cloned repository.

			bb uses the default repository for things like viewing and creating pull requests.

			The repository can be given as WORKSPACE/REPO or as the name of a git remote.
		`),
		Example: heredoc.Doc(`
			# Interactively select a default repository
			$ bb repo set-default

			# Set a repository explicitly
			$ bb repo set-default acme/widgets

			# Set a repository using a git remote name
			$ bb repo set-default upstream

			# View the current default repository
			$ bb repo set-default --view

			# Unset the current default repository
			$ bb repo set-default --unset
		`),
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				opts.Repo = args[0]
			}
			if err := cmdutil.MutuallyExclusive("specify only one of `--view` or `--unset`", opts.View, opts.Unset); err != nil {
				return err
			}
			if opts.Repo == "" && !opts.View && !opts.Unset && !opts.IO.CanPrompt() {
				return cmdutil.FlagErrorf("repository required when not running interactively")
			}
			if runF != nil {
				return runF(opts)
			}
			return setDefaultRun(cmd.Context(), opts)
		},
	}
	cmd.Flags().BoolVarP(&opts.View, "view", "v", false, "View the current default repository")
	cmd.Flags().BoolVarP(&opts.Unset, "unset", "u", false, "Unset the current default repository")
	return cmd
}

func setDefaultRun(ctx context.Context, opts *Options) error {
	remotes, err := cmdutil.BitbucketRemotes(ctx, opts.GitClient)
	if errors.Is(err, git.ErrNotARepo) {
		return errors.New("must be run from inside a git repository")
	}
	if err != nil {
		return err
	}
	if len(remotes) == 0 {
		return errors.New("none of the git remotes configured for this repository point to bitbucket.org")
	}
	cs := opts.IO.ColorScheme()
	current := currentDefault(remotes)

	switch {
	case opts.View:
		if current == nil {
			return errors.New("no default repository has been set; use `bb repo set-default` to select one")
		}
		fmt.Fprintln(opts.IO.Out, current.FullName())
		return nil
	case opts.Unset:
		if current == nil {
			return nil
		}
		for _, r := range remotes {
			if r.Resolved != "" {
				if err := opts.GitClient.UnsetRemoteResolution(ctx, r.Name); err != nil {
					return err
				}
			}
		}
		if opts.IO.IsStdoutTTY() {
			fmt.Fprintf(opts.IO.Out, "%s Unset %s as default repository\n", cs.SuccessIcon(), current.FullName())
		}
		return nil
	}

	repos := cmdutil.DistinctRepos(remotes)
	var chosen bbrepo.Repo
	if opts.Repo == "" {
		names := make([]string, len(repos))
		for i, r := range repos {
			names[i] = r.FullName()
		}
		i, err := opts.Prompter.Select("Which repository should be the default?", names[0], names)
		if err != nil {
			return err
		}
		chosen = repos[i]
	} else {
		chosen, err = matchRepo(opts.Repo, remotes)
		if err != nil {
			return err
		}
	}
	if err := cmdutil.SetDefaultRepo(ctx, opts.GitClient, remotes, chosen); err != nil {
		return err
	}
	if opts.IO.IsStdoutTTY() {
		fmt.Fprintf(opts.IO.Out, "%s Set %s as the default repository for the current directory\n", cs.SuccessIcon(), chosen.FullName())
	}
	return nil
}

func currentDefault(remotes []cmdutil.BitbucketRemote) *bbrepo.Repo {
	for _, r := range remotes {
		if r.Resolved == "base" {
			return &r.Repo
		}
	}
	return nil
}

// matchRepo accepts a remote name or WORKSPACE/REPO that one of the remotes points to.
func matchRepo(arg string, remotes []cmdutil.BitbucketRemote) (bbrepo.Repo, error) {
	for _, r := range remotes {
		if r.Name == arg {
			return r.Repo, nil
		}
	}
	want, err := bbrepo.FromFullName(arg, "")
	if err != nil {
		return bbrepo.Repo{}, err
	}
	for _, r := range remotes {
		if r.Repo.Equal(want) {
			return r.Repo, nil
		}
	}
	return bbrepo.Repo{}, fmt.Errorf("%s does not correspond to any git remotes", arg)
}
