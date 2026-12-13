// Package token is `bb auth token`.
package token

import (
	"errors"
	"fmt"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func NewCmdToken(f *cmdutil.Factory) *cobra.Command {
	var user string
	cmd := &cobra.Command{
		Use:   "token",
		Short: "Print the authentication token bb uses",
		Long: heredoc.Docf(`
			Print the API token bb uses for Bitbucket: BB_TOKEN if set, otherwise the active
			account's stored token.

			With %[1]s--user%[1]s, print that account's stored token instead.
		`, "`"),
		Example: heredoc.Doc(`
			# Run one command as another account, without switching
			$ BB_EMAIL=me@example.com BB_TOKEN=$(bb auth token --user me@example.com) bb pr list
		`),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := f.Config()
			if err != nil {
				return err
			}
			var creds config.Credentials
			account := ""
			if user == "" {
				creds, err = cfg.Credentials()
			} else {
				creds, err = cfg.CredentialsFor(user)
				account = " account " + user
			}
			var notFound *config.AccountNotFoundError
			if errors.Is(err, config.ErrNotLoggedIn) || errors.As(err, &notFound) {
				return fmt.Errorf("no token found for %s%s", config.Host, account)
			}
			if err != nil {
				return err
			}
			fmt.Fprintln(f.IOStreams.Out, creds.Token)
			return nil
		},
	}
	cmd.Flags().StringVarP(&user, "user", "u", "", "The account to output the token for, by email or nickname")
	_ = cmd.RegisterFlagCompletionFunc("user", cmdutil.CompleteAccounts(f))
	return cmd
}
