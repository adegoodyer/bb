// Package pr is `bb pr`.
package pr

import (
	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/pkg/cmd/pr/checkout"
	"github.com/adegoodyer/bb/pkg/cmd/pr/create"
	"github.com/adegoodyer/bb/pkg/cmd/pr/diff"
	"github.com/adegoodyer/bb/pkg/cmd/pr/list"
	"github.com/adegoodyer/bb/pkg/cmd/pr/view"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func NewCmdPR(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "pr <command>",
		Short:   "Manage pull requests",
		Long:    "Work with Bitbucket pull requests.",
		GroupID: "core",
		Example: heredoc.Doc(`
			$ bb pr checkout 353
			$ bb pr create --fill
			$ bb pr view --web
		`),
		Annotations: map[string]string{
			"help:arguments": heredoc.Doc(`
				A pull request can be supplied as argument in any of the following formats:
				- by number, e.g. "123";
				- by URL, e.g. "https://bitbucket.org/WORKSPACE/REPO/pull-requests/123"; or
				- by the name of its source branch, e.g. "patch-1".
			`),
		},
	}
	cmdutil.EnableRepoOverride(cmd, f)
	cmd.AddCommand(checkout.NewCmdCheckout(f, nil))
	cmd.AddCommand(create.NewCmdCreate(f, nil))
	cmd.AddCommand(diff.NewCmdDiff(f, nil))
	cmd.AddCommand(list.NewCmdList(f, nil))
	cmd.AddCommand(view.NewCmdView(f, nil))
	return cmd
}
