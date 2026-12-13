// Package cancel is `bb run cancel`.
package cancel

import (
	"context"
	"fmt"

	"github.com/adegoodyer/bb/internal/bitbucket"
	runshared "github.com/adegoodyer/bb/pkg/cmd/run/shared"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func NewCmdCancel(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "cancel [<run-id>]",
		Short: "Cancel a pipeline run",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id := ""
			if len(args) > 0 {
				id = args[0]
			}
			if id == "" && !f.IOStreams.CanPrompt() {
				return cmdutil.FlagErrorf("run ID required when not running interactively")
			}
			return cancelRun(cmd.Context(), f, id)
		},
	}
}

func cancelRun(ctx context.Context, f *cmdutil.Factory, id string) error {
	repo, err := f.BaseRepo()
	if err != nil {
		return err
	}
	httpClient, err := f.HttpClient(repo.Workspace)
	if err != nil {
		return err
	}
	client := bitbucket.NewClient(httpClient)
	cs := f.IOStreams.ColorScheme()
	var run *bitbucket.Pipeline
	if id == "" {
		run, err = runshared.SelectRun(ctx, client, repo, f.Prompter, cs)
	} else {
		run, err = runshared.FindRun(ctx, client, repo, id)
	}
	if err != nil {
		return err
	}
	if status, _ := run.GHStatus(); status == "completed" {
		return fmt.Errorf("cannot cancel run #%d: it has already completed", run.BuildNumber)
	}
	if err := client.StopPipeline(ctx, repo.Workspace, repo.Name, run.UUID); err != nil {
		return err
	}
	if f.IOStreams.IsStderrTTY() {
		fmt.Fprintf(f.IOStreams.ErrOut, "%s Request to cancel run #%d submitted.\n", cs.SuccessIcon(), run.BuildNumber)
	}
	return nil
}
