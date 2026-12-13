// Package rerun is `bb run rerun`.
package rerun

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bitbucket"
	runshared "github.com/adegoodyer/bb/pkg/cmd/run/shared"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func NewCmdRerun(f *cmdutil.Factory) *cobra.Command {
	var failed bool
	cmd := &cobra.Command{
		Use:   "rerun [<run-id>]",
		Short: "Rerun a run",
		Long: heredoc.Doc(`
			Start a new run of the same pipeline, on the same branch or commit, as an earlier run.

			Bitbucket's API can't rerun only a run's failed steps.
		`),
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id := ""
			if len(args) > 0 {
				id = args[0]
			}
			if failed {
				return fmt.Errorf("Bitbucket's API can't rerun only the failed steps; use `bb run rerun %s` to start a new run", runshared.RunID(id)) //nolint:staticcheck // proper noun
			}
			if id == "" && !f.IOStreams.CanPrompt() {
				return cmdutil.FlagErrorf("run ID required when not running interactively")
			}
			return rerunRun(cmd.Context(), f, id)
		},
	}
	cmd.Flags().BoolVar(&failed, "failed", false, "Not supported by Bitbucket")
	return cmd
}

func rerunRun(ctx context.Context, f *cmdutil.Factory, id string) error {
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
	var target any
	if err := json.Unmarshal(run.RawTarget, &target); err != nil {
		return fmt.Errorf("run #%d has no target to rerun: %w", run.BuildNumber, err)
	}
	next, err := client.TriggerPipeline(ctx, repo.Workspace, repo.Name, map[string]any{"target": target})
	if err != nil {
		return err
	}
	if f.IOStreams.IsStderrTTY() {
		fmt.Fprintf(f.IOStreams.ErrOut, "%s Requested rerun of run #%d as #%d\n", cs.SuccessIcon(), run.BuildNumber, next.BuildNumber)
	}
	return nil
}
