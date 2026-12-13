// Package auth is `bb auth`.
package auth

import (
	"github.com/adegoodyer/bb/pkg/cmd/auth/gitcredential"
	"github.com/adegoodyer/bb/pkg/cmd/auth/login"
	"github.com/adegoodyer/bb/pkg/cmd/auth/logout"
	"github.com/adegoodyer/bb/pkg/cmd/auth/setupgit"
	"github.com/adegoodyer/bb/pkg/cmd/auth/status"
	authswitch "github.com/adegoodyer/bb/pkg/cmd/auth/switch"
	"github.com/adegoodyer/bb/pkg/cmd/auth/token"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func NewCmdAuth(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "auth <command>",
		Short:   "Authenticate bb with Bitbucket",
		GroupID: "core",
	}
	cmd.AddCommand(gitcredential.NewCmdGitCredential(f))
	cmd.AddCommand(login.NewCmdLogin(f, nil))
	cmd.AddCommand(logout.NewCmdLogout(f))
	cmd.AddCommand(setupgit.NewCmdSetupGit(f))
	cmd.AddCommand(status.NewCmdStatus(f, nil))
	cmd.AddCommand(authswitch.NewCmdSwitch(f))
	cmd.AddCommand(token.NewCmdToken(f))
	return cmd
}
