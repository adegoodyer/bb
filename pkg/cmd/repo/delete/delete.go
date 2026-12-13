// Package delete is `bb repo delete`.
package delete

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func NewCmdDelete(f *cmdutil.Factory) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete [<repository>]",
		Short: "Delete a repository",
		Long: heredoc.Doc(`
			Delete a Bitbucket repository.

			With no argument, deletes the current repository. Otherwise, deletes the specified repository.

			Deletion requires authorization with the delete:repository:bitbucket scope.
		`),
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: cmdutil.CompleteRepoArg(f),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !yes && !f.IOStreams.CanPrompt() {
				return cmdutil.FlagErrorf("--yes required when not running interactively")
			}
			return deleteRun(cmd.Context(), f, args, yes)
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "Confirm deletion without prompting")
	return cmd
}

func deleteRun(ctx context.Context, f *cmdutil.Factory, args []string, yes bool) error {
	var repo bbrepo.Repo
	var err error
	if len(args) > 0 {
		cfg, err := f.Config()
		if err != nil {
			return err
		}
		repo, err = bbrepo.FromFullName(args[0], cfg.Get("default_workspace"))
		if err != nil {
			return err
		}
	} else if repo, err = f.BaseRepo(); err != nil {
		return err
	}

	if !yes {
		typed, err := f.Prompter.Input(fmt.Sprintf("Type %s to confirm deletion:", repo.FullName()), "")
		if err != nil {
			return err
		}
		if !strings.EqualFold(strings.TrimSpace(typed), repo.FullName()) {
			return errors.New("confirmation did not match repository name")
		}
	}

	httpClient, err := f.HttpClient(repo.Workspace)
	if err != nil {
		return err
	}
	if err := bitbucket.NewClient(httpClient).DeleteRepository(ctx, repo.Workspace, repo.Name); err != nil {
		return err
	}
	if f.IOStreams.IsStdoutTTY() {
		fmt.Fprintf(f.IOStreams.Out, "%s Deleted repository %s\n", f.IOStreams.ColorScheme().SuccessIcon(), repo.FullName())
	}
	return nil
}
