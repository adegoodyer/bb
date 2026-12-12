// Package ready is `bb pr ready`.
package ready

import (
	"context"
	"fmt"
	"strings"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/pkg/cmd/pr/shared"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

type Options struct {
	shared.Deps
	Selector string
	Undo     bool
}

func NewCmdReady(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Deps: shared.NewDeps(f)}
	cmd := &cobra.Command{
		Use:   "ready [<number> | <url> | <branch>]",
		Short: "Mark a pull request as ready for review",
		Long: heredoc.Doc(`
			Mark a pull request as ready for review.

			Without an argument, the pull request that belongs to the current branch
			is marked as ready.

			If supported by your plan, convert to draft with ` + "`--undo`" + `.
		`),
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: shared.CompletePRs(f),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				opts.Selector = args[0]
			}
			if runF != nil {
				return runF(opts)
			}
			return readyRun(cmd.Context(), opts)
		},
	}
	cmd.Flags().BoolVar(&opts.Undo, "undo", false, `Convert a pull request to "draft"`)
	return cmd
}

func readyRun(ctx context.Context, opts *Options) error {
	client, pr, repo, err := opts.Find(ctx, opts.Selector)
	if err != nil {
		return err
	}
	cs := opts.IO.ColorScheme()
	ref := shared.Ref(repo, pr)
	if pr.State != "OPEN" {
		return fmt.Errorf("pull request %s is %s. Only open pull requests can be marked as \"ready for review\"", ref, strings.ToLower(pr.GHState()))
	}
	switch {
	case !opts.Undo && !pr.Draft:
		fmt.Fprintf(opts.IO.ErrOut, "%s Pull request %s is already \"ready for review\"\n", cs.WarningIcon(), ref)
		return nil
	case opts.Undo && pr.Draft:
		fmt.Fprintf(opts.IO.ErrOut, "%s Pull request %s is already \"in draft\"\n", cs.WarningIcon(), ref)
		return nil
	}
	if _, err := client.UpdatePullRequest(ctx, repo.Workspace, repo.Name, pr.ID, map[string]any{"title": pr.Title, "draft": opts.Undo}); err != nil {
		return err
	}
	if opts.Undo {
		fmt.Fprintf(opts.IO.ErrOut, "%s Pull request %s is converted to \"draft\"\n", cs.SuccessIcon(), ref)
	} else {
		fmt.Fprintf(opts.IO.ErrOut, "%s Pull request %s is marked as \"ready for review\"\n", cs.SuccessIcon(), ref)
	}
	return nil
}
