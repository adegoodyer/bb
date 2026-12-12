// Package reopen is `bb pr reopen`, which explains that Bitbucket can't reopen PRs.
package reopen

import (
	"context"
	"fmt"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/pkg/cmd/pr/shared"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func NewCmdReopen(f *cmdutil.Factory) *cobra.Command {
	deps := shared.NewDeps(f)
	return &cobra.Command{
		Use:   "reopen {<number> | <url> | <branch>}",
		Short: "Reopen a pull request",
		Long: heredoc.Doc(`
			Bitbucket can't reopen a declined pull request, through the API or the website.
			This command explains how to create a new one from the same branch.
		`),
		ValidArgsFunction: shared.CompletePRs(f),
		Args:              cmdutil.ExactArgs(1, "cannot reopen pull request: number, url, or branch required"),
		RunE: func(cmd *cobra.Command, args []string) error {
			return reopenRun(cmd.Context(), deps, args[0])
		},
	}
}

func reopenRun(ctx context.Context, deps shared.Deps, selector string) error {
	_, pr, repo, err := deps.Find(ctx, selector)
	if err != nil {
		return err
	}
	label := fmt.Sprintf("%s (%s)", shared.Ref(repo, pr), pr.Title)
	switch pr.GHState() {
	case "OPEN":
		fmt.Fprintf(deps.IO.ErrOut, "%s Pull request %s is already open\n", deps.IO.ColorScheme().WarningIcon(), label)
		return nil
	case "MERGED":
		return fmt.Errorf("pull request %s can't be reopened because it was already merged", label)
	}
	return fmt.Errorf("Bitbucket can't reopen a declined pull request; create a new one with: bb pr create --head %s", pr.Source.Branch.Name) //nolint:staticcheck // proper noun
}
