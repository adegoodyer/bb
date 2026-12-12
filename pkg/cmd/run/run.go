// Package run is `bb run` (alias `bb pipeline`), for Bitbucket Pipelines runs.
package run

import (
	"github.com/adegoodyer/bb/pkg/cmd/run/cancel"
	"github.com/adegoodyer/bb/pkg/cmd/run/list"
	"github.com/adegoodyer/bb/pkg/cmd/run/rerun"
	"github.com/adegoodyer/bb/pkg/cmd/run/view"
	"github.com/adegoodyer/bb/pkg/cmd/run/watch"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func NewCmdRun(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "run <command>",
		Aliases: []string{"pipeline", "pipelines"},
		Short:   "View details about pipeline runs",
		Long:    "List, view, and watch recent Bitbucket Pipelines runs.",
		GroupID: "pipelines",
	}
	cmdutil.EnableRepoOverride(cmd, f)
	cmd.AddCommand(cancel.NewCmdCancel(f))
	cmd.AddCommand(list.NewCmdList(f, nil))
	cmd.AddCommand(rerun.NewCmdRerun(f))
	cmd.AddCommand(view.NewCmdView(f, nil))
	cmd.AddCommand(watch.NewCmdWatch(f))
	return cmd
}
