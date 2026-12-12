// Package logout is `bb auth logout`.
package logout

import (
	"errors"
	"fmt"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func NewCmdLogout(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Log out of Bitbucket",
		Long: heredoc.Doc(`
			Remove the stored authentication configuration for Bitbucket.

			This only removes it locally; it does not revoke the API token.
			Revoke tokens at https://id.atlassian.com/manage-profile/security/api-tokens
		`),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := f.Config()
			if err != nil {
				return err
			}
			user := cfg.User()
			if err := cfg.Logout(); errors.Is(err, config.ErrNotLoggedIn) {
				return fmt.Errorf("not logged in to %s", config.Host)
			} else if err != nil {
				return err
			}
			if f.IOStreams.IsStderrTTY() {
				cs := f.IOStreams.ColorScheme()
				fmt.Fprintf(f.IOStreams.ErrOut, "%s Logged out of %s account %s\n", cs.SuccessIcon(), config.Host, cs.Bold(user))
			}
			return nil
		},
	}
}
