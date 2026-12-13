// Package close is `bb pr close`.
package close

import (
	"context"
	"fmt"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/pkg/cmd/pr/shared"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

type Options struct {
	shared.Deps
	Selector     string
	Comment      string
	DeleteBranch bool
}

func NewCmdClose(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Deps: shared.NewDeps(f)}
	cmd := &cobra.Command{
		Use:   "close {<number> | <url> | <branch>}",
		Short: "Close a pull request",
		Long: heredoc.Doc(`
			Close (decline) a pull request.

			Bitbucket can't reopen a declined pull request; a new one has to be created.
		`),
		ValidArgsFunction: shared.CompletePRs(f),
		Args:              cmdutil.ExactArgs(1, "cannot close pull request: number, url, or branch required"),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.Selector = args[0]
			if runF != nil {
				return runF(opts)
			}
			return closeRun(cmd.Context(), opts)
		},
	}
	cmd.Flags().StringVarP(&opts.Comment, "comment", "c", "", "Leave a closing comment")
	cmd.Flags().BoolVarP(&opts.DeleteBranch, "delete-branch", "d", false, "Delete the local and remote branch after close")
	return cmd
}

func closeRun(ctx context.Context, opts *Options) error {
	client, pr, repo, err := opts.Find(ctx, opts.Selector)
	if err != nil {
		return err
	}
	cs := opts.IO.ColorScheme()
	label := fmt.Sprintf("%s (%s)", shared.Ref(repo, pr), pr.Title)
	switch pr.GHState() {
	case "CLOSED":
		fmt.Fprintf(opts.IO.ErrOut, "%s Pull request %s is already closed\n", cs.WarningIcon(), label)
		return nil
	case "MERGED":
		return fmt.Errorf("pull request %s can't be closed because it was already merged", label)
	}

	if opts.Comment != "" {
		if _, err := client.CreateComment(ctx, repo.Workspace, repo.Name, pr.ID, opts.Comment, nil); err != nil {
			return err
		}
	}
	if err := client.DeclinePullRequest(ctx, repo.Workspace, repo.Name, pr.ID); err != nil {
		return err
	}
	fmt.Fprintf(opts.IO.ErrOut, "%s Closed pull request %s\n", cs.SuccessIcon(), label)

	if !opts.DeleteBranch {
		return nil
	}
	branch := pr.Source.Branch.Name
	if pr.IsCrossRepository() {
		fmt.Fprintf(opts.IO.ErrOut, "%s Skipped deleting the remote branch of a pull request from a fork\n", cs.WarningIcon())
	} else if err := client.DeleteBranch(ctx, repo.Workspace, repo.Name, branch); err != nil {
		return fmt.Errorf("failed to delete remote branch %s: %w", branch, err)
	}
	msg, err := shared.DeleteLocalBranch(ctx, opts.GitClient, branch, pr.Destination.Branch.Name)
	if err != nil {
		return err
	}
	if msg == "" && !pr.IsCrossRepository() {
		msg = "Deleted branch " + branch
	}
	if msg != "" {
		fmt.Fprintf(opts.IO.ErrOut, "%s %s\n", cs.SuccessIcon(), msg)
	}
	return nil
}
