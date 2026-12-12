// Package config is `bb config`.
package config

import (
	"fmt"

	"github.com/MakeNowJust/heredoc"
	bbconfig "github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func NewCmdConfig(f *cmdutil.Factory) *cobra.Command {
	long := "Display or change configuration settings for bb.\n\nCurrent respected settings:\n"
	for _, o := range bbconfig.Options {
		long += fmt.Sprintf("- `%s`: %s", o.Key, o.Description)
		if len(o.Allowed) > 0 {
			long += fmt.Sprintf(" {%s}", joinPipes(o.Allowed))
		}
		if o.DefaultValue != "" {
			long += fmt.Sprintf(" (default %s)", o.DefaultValue)
		}
		long += "\n"
	}
	cmd := &cobra.Command{
		Use:   "config <command>",
		Short: "Manage configuration for bb",
		Long:  long,
		Example: heredoc.Doc(`
			$ bb config set git_protocol ssh
			$ bb config get default_workspace
			$ bb config list
		`),
	}
	cmdutil.DisableAuthCheck(cmd)
	cmd.AddCommand(newCmdGet(f), newCmdSet(f), newCmdList(f))
	return cmd
}

func joinPipes(values []string) string {
	s := ""
	for i, v := range values {
		if i > 0 {
			s += "|"
		}
		s += v
	}
	return s
}

func newCmdGet(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "get <key>",
		Short: "Print the value of a given configuration key",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !bbconfig.Known(args[0]) {
				return &bbconfig.UnknownKeyError{Key: args[0]}
			}
			cfg, err := f.Config()
			if err != nil {
				return err
			}
			if v := cfg.Get(args[0]); v != "" {
				fmt.Fprintln(f.IOStreams.Out, v)
			}
			return nil
		},
	}
}

func newCmdSet(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "set <key> <value>",
		Short: "Update configuration with a value for the given key",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := f.Config()
			if err != nil {
				return err
			}
			if err := cfg.Set(args[0], args[1]); err != nil {
				return err
			}
			return cfg.Write()
		},
	}
}

func newCmdList(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "Print a list of configuration keys and values",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := f.Config()
			if err != nil {
				return err
			}
			for _, o := range bbconfig.Options {
				fmt.Fprintf(f.IOStreams.Out, "%s=%s\n", o.Key, cfg.Get(o.Key))
			}
			return nil
		},
	}
}
