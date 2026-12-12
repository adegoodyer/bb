// Package token is `bb auth token`.
package token

import (
	"errors"
	"fmt"

	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func NewCmdToken(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "token",
		Short: "Print the authentication token bb uses",
		Long:  "Print the API token bb uses for Bitbucket: BB_TOKEN if set, otherwise the stored token.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := f.Config()
			if err != nil {
				return err
			}
			creds, err := cfg.Credentials()
			if errors.Is(err, config.ErrNotLoggedIn) {
				return fmt.Errorf("no token found for %s", config.Host)
			}
			if err != nil {
				return err
			}
			fmt.Fprintln(f.IOStreams.Out, creds.Token)
			return nil
		},
	}
}
