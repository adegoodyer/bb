// Package watch is `bb run watch`.
package watch

import (
	"context"
	"fmt"
	"time"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bitbucket"
	runshared "github.com/adegoodyer/bb/pkg/cmd/run/shared"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func NewCmdWatch(f *cmdutil.Factory) *cobra.Command {
	var interval int
	var exitStatus bool
	cmd := &cobra.Command{
		Use:   "watch [<run-id>]",
		Short: "Watch a run until it completes, showing its progress",
		Long: heredoc.Doc(`
			Watch a run until it completes, showing its steps' progress.

			With ` + "`--exit-status`" + `, exit with a non-zero status if the run fails.
		`),
		Example: heredoc.Doc(`
			# Watch a run until it's done
			$ bb run watch 42

			# Run some other command when the run is finished
			$ bb run watch 42 && notify-send 'run is done!'
		`),
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id := ""
			if len(args) > 0 {
				id = args[0]
			}
			if id == "" && !f.IOStreams.CanPrompt() {
				return cmdutil.FlagErrorf("run ID required when not running interactively")
			}
			if interval < 0 {
				return cmdutil.FlagErrorf("invalid interval: %d", interval)
			}
			return watchRun(cmd.Context(), f, id, time.Duration(interval)*time.Second, exitStatus)
		},
	}
	cmd.Flags().IntVarP(&interval, "interval", "i", 3, "Refresh interval in seconds")
	cmd.Flags().BoolVar(&exitStatus, "exit-status", false, "Exit with non-zero status if run fails")
	return cmd
}

func watchRun(ctx context.Context, f *cmdutil.Factory, id string, interval time.Duration, exitStatus bool) error {
	repo, err := f.BaseRepo()
	if err != nil {
		return err
	}
	httpClient, err := f.HttpClient(repo.Workspace)
	if err != nil {
		return err
	}
	client := bitbucket.NewClient(httpClient)
	ios := f.IOStreams
	cs := ios.ColorScheme()

	var run *bitbucket.Pipeline
	if id == "" {
		run, err = runshared.SelectRun(ctx, client, repo, f.Prompter, cs)
	} else {
		run, err = runshared.FindRun(ctx, client, repo, id)
	}
	if err != nil {
		return err
	}
	label := fmt.Sprintf("Run %s (#%d)", run.Name(), run.BuildNumber)
	if status, conclusion := run.GHStatus(); status == "completed" {
		fmt.Fprintf(ios.Out, "%s has already completed with '%s'\n", label, conclusion)
		return result(exitStatus, conclusion)
	}

	for {
		steps, err := client.PipelineSteps(ctx, repo.Workspace, repo.Name, run.UUID)
		if err != nil {
			return err
		}
		status, conclusion := run.GHStatus()
		if ios.IsStdoutTTY() {
			fmt.Fprint(ios.Out, "\x1b[H\x1b[2J")
			fmt.Fprintf(ios.Out, "Refreshing run status every %d seconds. Press Ctrl+C to quit.\n\n", int(interval.Seconds()))
			mark, color := runshared.Symbol(cs, status, conclusion)
			fmt.Fprintf(ios.Out, "%s %s %s · #%d\n\n", color(mark), cs.Cyan(run.Branch()), cs.Bold(run.Name()), run.BuildNumber)
			for _, s := range steps {
				st, c := s.GHStatus()
				m, col := runshared.Symbol(cs, st, c)
				fmt.Fprintf(ios.Out, "%s %s\n", col(m), s.Name)
			}
			fmt.Fprintln(ios.Out)
		}
		if status == "completed" {
			mark, color := runshared.Symbol(cs, status, conclusion)
			fmt.Fprintf(ios.Out, "%s %s completed with '%s'\n", color(mark), label, conclusion)
			return result(exitStatus, conclusion)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(interval):
		}
		if run, err = client.GetPipeline(ctx, repo.Workspace, repo.Name, run.UUID); err != nil {
			return err
		}
	}
}

func result(exitStatus bool, conclusion string) error {
	if exitStatus && conclusion != "success" {
		return cmdutil.ErrSilent
	}
	return nil
}
