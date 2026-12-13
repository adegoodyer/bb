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
	var user string
	cmd := &cobra.Command{
		Use:   "logout",
		Short: "Log out of a Bitbucket account",
		Long: heredoc.Doc(`
			Remove the stored authentication configuration for a Bitbucket account. If it was
			the active account and others are stored, bb switches to one of them.

			This only removes it locally; it does not revoke the API token.
			Revoke tokens at https://id.atlassian.com/manage-profile/security/api-tokens
		`),
		Example: heredoc.Doc(`
			# Log out, choosing the account from a list if there are several
			$ bb auth logout

			# Log out of a specific account
			$ bb auth logout --user me@example.com
		`),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return logoutRun(f, user)
		},
	}
	cmd.Flags().StringVarP(&user, "user", "u", "", "The account to log out of, by email or nickname")
	_ = cmd.RegisterFlagCompletionFunc("user", cmdutil.CompleteAccounts(f))
	return cmd
}

func logoutRun(f *cmdutil.Factory, user string) error {
	cfg, err := f.Config()
	if err != nil {
		return err
	}
	target, err := choose(f, cfg, user)
	if err != nil {
		return err
	}
	if err := cfg.Logout(target.ID()); err != nil {
		return err
	}
	if !f.IOStreams.IsStderrTTY() {
		return nil
	}
	cs := f.IOStreams.ColorScheme()
	fmt.Fprintf(f.IOStreams.ErrOut, "%s Logged out of %s account %s\n", cs.SuccessIcon(), config.Host, cs.Bold(target.String()))
	if target.Active {
		for _, a := range cfg.Accounts() {
			if a.Active {
				fmt.Fprintf(f.IOStreams.ErrOut, "%s Switched active account for %s to %s\n", cs.SuccessIcon(), config.Host, cs.Bold(a.String()))
			}
		}
	}
	return nil
}

func choose(f *cmdutil.Factory, cfg *config.Config, user string) (config.Account, error) {
	accounts := cfg.Accounts()
	switch {
	case len(accounts) == 0:
		return config.Account{}, fmt.Errorf("not logged in to %s", config.Host)
	case user != "":
		return cfg.FindAccount(user)
	case len(accounts) == 1:
		return accounts[0], nil
	case !f.IOStreams.CanPrompt():
		return config.Account{}, errors.New("unable to determine which account to log out of, please specify `--user`")
	}
	options := make([]string, len(accounts))
	for i, a := range accounts {
		options[i] = a.String()
	}
	i, err := f.Prompter.Select("What account do you want to log out of?", "", options)
	if err != nil {
		return config.Account{}, err
	}
	return accounts[i], nil
}
