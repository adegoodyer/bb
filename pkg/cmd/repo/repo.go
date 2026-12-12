// Package repo is `bb repo`.
package repo

import (
	"github.com/adegoodyer/bb/pkg/cmd/repo/clone"
	"github.com/adegoodyer/bb/pkg/cmd/repo/create"
	repodelete "github.com/adegoodyer/bb/pkg/cmd/repo/delete"
	"github.com/adegoodyer/bb/pkg/cmd/repo/deploykey"
	"github.com/adegoodyer/bb/pkg/cmd/repo/edit"
	"github.com/adegoodyer/bb/pkg/cmd/repo/fork"
	"github.com/adegoodyer/bb/pkg/cmd/repo/list"
	"github.com/adegoodyer/bb/pkg/cmd/repo/rename"
	"github.com/adegoodyer/bb/pkg/cmd/repo/setdefault"
	reposync "github.com/adegoodyer/bb/pkg/cmd/repo/sync"
	"github.com/adegoodyer/bb/pkg/cmd/repo/view"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func NewCmdRepo(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "repo <command>",
		Short:   "Manage repositories",
		Long:    "Work with Bitbucket repositories.",
		GroupID: "core",
		Example: "$ bb repo view acme/widgets\n$ bb repo clone acme/widgets",
	}
	cmd.AddCommand(clone.NewCmdClone(f, nil))
	cmd.AddCommand(create.NewCmdCreate(f, nil))
	cmd.AddCommand(repodelete.NewCmdDelete(f))
	cmd.AddCommand(deploykey.NewCmdDeployKey(f))
	cmd.AddCommand(edit.NewCmdEdit(f))
	cmd.AddCommand(fork.NewCmdFork(f, nil))
	cmd.AddCommand(list.NewCmdList(f, nil))
	cmd.AddCommand(rename.NewCmdRename(f))
	cmd.AddCommand(setdefault.NewCmdSetDefault(f, nil))
	cmd.AddCommand(reposync.NewCmdSync(f))
	cmd.AddCommand(view.NewCmdView(f, nil))
	return cmd
}
