// Package root is the top-level bb command.
package root

import (
	"fmt"

	"github.com/adegoodyer/bb/pkg/cmd/api"
	"github.com/adegoodyer/bb/pkg/cmd/auth"
	"github.com/adegoodyer/bb/pkg/cmd/repo"
	"github.com/adegoodyer/bb/pkg/cmd/version"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func NewCmdRoot(f *cmdutil.Factory) *cobra.Command {
	// Run every ancestor's PersistentPreRunE, so -R handling doesn't skip the auth check.
	cobra.EnableTraverseRunHooks = true
	cmd := &cobra.Command{
		Use:           "bb <command> <subcommand> [flags]",
		Example:       "$ bb auth login\n$ bb api user",
		Short:         "Bitbucket CLI",
		Long:          "Work seamlessly with Bitbucket from the command line.",
		SilenceErrors: true,
		SilenceUsage:  true,
		Version:       f.Version,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if !cmdutil.IsAuthCheckEnabled(cmd) {
				return nil
			}
			cfg, err := f.Config()
			if err != nil {
				return err
			}
			return cmdutil.CheckAuth(cfg)
		},
	}
	cmd.SetVersionTemplate(version.Format(f.Version, f.Date))
	cmd.PersistentFlags().Bool("help", false, "Show help for command")
	cmd.Flags().Bool("version", false, "Show bb version")
	cmd.SetHelpFunc(helpFunc(f.IOStreams))
	cmd.SetUsageFunc(func(c *cobra.Command) error {
		fmt.Fprintf(c.ErrOrStderr(), "Usage:  %s\n", c.UseLine())
		if flags := c.LocalFlags().FlagUsages(); flags != "" {
			fmt.Fprintf(c.ErrOrStderr(), "\nFlags:\n%s", flags)
		}
		return nil
	})
	cmd.SetOut(f.IOStreams.Out)
	cmd.SetErr(f.IOStreams.ErrOut)

	cmd.AddGroup(&cobra.Group{ID: "core", Title: "CORE COMMANDS"})
	cmd.AddCommand(api.NewCmdApi(f, nil))
	cmd.AddCommand(repo.NewCmdRepo(f))
	authCmd := auth.NewCmdAuth(f)
	cmdutil.DisableAuthCheck(authCmd)
	cmd.AddCommand(authCmd)
	versionCmd := version.NewCmdVersion(f)
	cmdutil.DisableAuthCheck(versionCmd)
	cmd.AddCommand(versionCmd)

	cmd.InitDefaultHelpCmd()
	cmd.InitDefaultCompletionCmd()
	for _, c := range cmd.Commands() {
		switch c.Name() {
		case "help":
			c.Hidden = true
		case "completion":
			c.Short = "Generate shell completion scripts"
		}
	}
	return cmd
}
