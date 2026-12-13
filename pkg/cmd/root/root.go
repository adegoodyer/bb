// Package root is the top-level bb command.
package root

import (
	"fmt"
	"os"

	"github.com/adegoodyer/bb/pkg/cmd/api"
	"github.com/adegoodyer/bb/pkg/cmd/auth"
	"github.com/adegoodyer/bb/pkg/cmd/browse"
	"github.com/adegoodyer/bb/pkg/cmd/cache"
	"github.com/adegoodyer/bb/pkg/cmd/completion"
	configcmd "github.com/adegoodyer/bb/pkg/cmd/config"
	"github.com/adegoodyer/bb/pkg/cmd/downloads"
	"github.com/adegoodyer/bb/pkg/cmd/gist"
	"github.com/adegoodyer/bb/pkg/cmd/gpgkey"
	"github.com/adegoodyer/bb/pkg/cmd/issue"
	"github.com/adegoodyer/bb/pkg/cmd/org"
	"github.com/adegoodyer/bb/pkg/cmd/pr"
	"github.com/adegoodyer/bb/pkg/cmd/repo"
	"github.com/adegoodyer/bb/pkg/cmd/ruleset"
	"github.com/adegoodyer/bb/pkg/cmd/run"
	"github.com/adegoodyer/bb/pkg/cmd/schedule"
	"github.com/adegoodyer/bb/pkg/cmd/search"
	"github.com/adegoodyer/bb/pkg/cmd/secret"
	"github.com/adegoodyer/bb/pkg/cmd/sshkey"
	"github.com/adegoodyer/bb/pkg/cmd/status"
	"github.com/adegoodyer/bb/pkg/cmd/variable"
	"github.com/adegoodyer/bb/pkg/cmd/version"
	"github.com/adegoodyer/bb/pkg/cmd/workflow"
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
			cfg, err := f.Config()
			if err != nil {
				return err
			}
			f.IOStreams.SetPager(pagerCommand(cfg.Get("pager")))
			if !cmdutil.IsAuthCheckEnabled(cmd) {
				return nil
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
		if flags := cmdutil.FlagUsages(c.LocalFlags()); flags != "" {
			fmt.Fprintf(c.ErrOrStderr(), "\nFlags:\n%s", flags)
		}
		return nil
	})
	cmd.SetOut(f.IOStreams.Out)
	cmd.SetErr(f.IOStreams.ErrOut)

	cmd.AddGroup(&cobra.Group{ID: "core", Title: "CORE COMMANDS"})
	cmd.AddGroup(&cobra.Group{ID: "pipelines", Title: "PIPELINES COMMANDS"})
	cmd.AddCommand(api.NewCmdApi(f, nil))
	cmd.AddCommand(browse.NewCmdBrowse(f, nil))
	cmd.AddCommand(cache.NewCmdCache(f))
	cmd.AddCommand(configcmd.NewCmdConfig(f))
	cmd.AddCommand(downloads.NewCmdDownloads(f))
	cmd.AddCommand(gist.NewCmdGist(f))
	cmd.AddCommand(gpgkey.NewCmdGPGKey(f))
	cmd.AddCommand(issue.NewCmdIssue())
	cmd.AddCommand(org.NewCmdOrg(f))
	cmd.AddCommand(pr.NewCmdPR(f))
	cmd.AddCommand(repo.NewCmdRepo(f))
	cmd.AddCommand(ruleset.NewCmdRuleset(f))
	cmd.AddCommand(run.NewCmdRun(f))
	cmd.AddCommand(schedule.NewCmdSchedule(f))
	cmd.AddCommand(search.NewCmdSearch(f))
	cmd.AddCommand(secret.NewCmdSecret(f))
	cmd.AddCommand(sshkey.NewCmdSSHKey(f))
	cmd.AddCommand(status.NewCmdStatus(f))
	cmd.AddCommand(variable.NewCmdVariable(f))
	cmd.AddCommand(workflow.NewCmdWorkflow(f))
	authCmd := auth.NewCmdAuth(f)
	cmdutil.DisableAuthCheck(authCmd)
	cmd.AddCommand(authCmd)
	versionCmd := version.NewCmdVersion(f)
	cmdutil.DisableAuthCheck(versionCmd)
	cmd.AddCommand(versionCmd)

	addHelpTopics(cmd, f.IOStreams)

	cmd.CompletionOptions.DisableDefaultCmd = true
	cmd.AddCommand(completion.NewCmdCompletion(f))
	cmd.InitDefaultHelpCmd()
	for _, c := range cmd.Commands() {
		if c.Name() == "help" {
			c.Hidden = true
		}
	}
	return cmd
}

// pagerCommand picks BB_PAGER, then the pager config key, then PAGER.
func pagerCommand(configured string) string {
	if p, ok := os.LookupEnv("BB_PAGER"); ok {
		return p
	}
	if configured != "" {
		return configured
	}
	return os.Getenv("PAGER")
}
