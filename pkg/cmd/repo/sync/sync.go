// Package sync is `bb repo sync`, which syncs a local branch (Bitbucket can't sync forks).
package sync

import (
	"context"
	"errors"
	"fmt"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func NewCmdSync(f *cmdutil.Factory) *cobra.Command {
	var branch, source string
	var force bool
	cmd := &cobra.Command{
		Use:   "sync [<destination-repository>]",
		Short: "Sync a repository",
		Long: heredoc.Doc(`
			Sync a branch of the local repository from its Bitbucket remote.

			The source is the default repository for the current directory (see
			` + "`bb repo set-default`" + `), or ` + "`--source`" + `. The branch defaults to the source's main branch.
			The local branch is fast-forwarded; ` + "`--force`" + ` resets it to the remote instead.

			Bitbucket's API can't sync a fork with its parent, so only local syncing is supported.
		`),
		Example: heredoc.Doc(`
			# Sync the local main branch from the default repository
			$ bb repo sync

			# Sync a specific branch from upstream, discarding local changes
			$ bb repo sync --source acme/widgets --branch develop --force
		`),
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				return errors.New("Bitbucket's API can't sync a fork; run `bb repo sync` inside a clone of it to sync your local branch") //nolint:staticcheck // proper noun
			}
			return syncRun(cmd.Context(), f, source, branch, force)
		},
	}
	cmd.Flags().StringVarP(&branch, "branch", "b", "", "Branch to sync (default [default branch])")
	cmd.Flags().StringVarP(&source, "source", "s", "", "Source repository")
	cmd.Flags().BoolVar(&force, "force", false, "Hard reset the local branch to match the source repository")
	_ = cmd.RegisterFlagCompletionFunc("branch", cmdutil.CompleteBranches(f))
	return cmd
}

func syncRun(ctx context.Context, f *cmdutil.Factory, source, branch string, force bool) error {
	var src bbrepo.Repo
	var err error
	if source != "" {
		if src, err = bbrepo.FromFullName(source, ""); err != nil {
			return err
		}
	} else if src, err = f.BaseRepo(); err != nil {
		return err
	}

	g := f.GitClient
	remotes, err := cmdutil.BitbucketRemotes(ctx, g)
	if err != nil {
		return err
	}
	remote := ""
	for _, r := range remotes {
		if r.Repo.Equal(src) {
			remote = r.Name
			break
		}
	}
	if remote == "" {
		return fmt.Errorf("no git remote points to %s", src.FullName())
	}

	if branch == "" {
		httpClient, err := f.HttpClient(src.Workspace)
		if err != nil {
			return err
		}
		repo, err := bitbucket.NewClient(httpClient).GetRepository(ctx, src.Workspace, src.Name)
		if err != nil {
			return err
		}
		branch = repo.DefaultBranch()
	}

	remoteRef := fmt.Sprintf("refs/remotes/%s/%s", remote, branch)
	if err := g.Run(ctx, "fetch", "--quiet", remote, fmt.Sprintf("+refs/heads/%s:%s", branch, remoteRef)); err != nil {
		return err
	}
	current, _ := g.CurrentBranch(ctx)
	switch {
	case !g.HasLocalBranch(ctx, branch):
		if _, err := g.Output(ctx, "branch", branch, remoteRef); err != nil {
			return err
		}
	default:
		_, notAncestor := g.Output(ctx, "merge-base", "--is-ancestor", "refs/heads/"+branch, remoteRef)
		if notAncestor != nil && !force {
			return errors.New("can't sync because there are diverging changes; use `--force` to overwrite the local branch")
		}
		switch {
		case current == branch && force:
			err = g.Run(ctx, "reset", "--quiet", "--hard", remoteRef)
		case current == branch:
			err = g.Run(ctx, "merge", "--quiet", "--ff-only", remoteRef)
		default:
			_, err = g.Output(ctx, "update-ref", "refs/heads/"+branch, remoteRef)
		}
		if err != nil {
			return err
		}
	}
	if f.IOStreams.IsStdoutTTY() {
		fmt.Fprintf(f.IOStreams.Out, "%s Synced the %q branch from %q to local repository\n", f.IOStreams.ColorScheme().SuccessIcon(), branch, src.FullName())
	}
	return nil
}
