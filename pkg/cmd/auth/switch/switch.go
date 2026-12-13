// Package authswitch is `bb auth switch`.
package authswitch

import (
	"errors"
	"fmt"
	"os"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func NewCmdSwitch(f *cmdutil.Factory) *cobra.Command {
	var user string
	cmd := &cobra.Command{
		Use:   "switch",
		Short: "Switch active Bitbucket account",
		Long: heredoc.Docf(`
			Switch the active account, along with its default workspace.

			bb and git use the account that belongs to the workspace they act on, whichever is
			active. The active account is used when several accounts or none belong to it, and
			for commands about yourself, such as %[1]sbb ssh-key%[1]s.

			The change applies to every terminal. With two accounts, bb switches to the other
			one. With more, choose one with %[1]s--user%[1]s or at the prompt.

			For a list of accounts, run %[1]sbb auth status%[1]s. To add one, run %[1]sbb auth login%[1]s.
		`, "`"),
		Example: heredoc.Doc(`
			# Switch to the other account, or pick one from a list
			$ bb auth switch

			# Switch to a specific account
			$ bb auth switch --user me@example.com
		`),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return switchRun(f, user)
		},
	}
	cmd.Flags().StringVarP(&user, "user", "u", "", "The account to switch to, by email or nickname")
	_ = cmd.RegisterFlagCompletionFunc("user", cmdutil.CompleteAccounts(f))
	return cmd
}

func switchRun(f *cmdutil.Factory, user string) error {
	cfg, err := f.Config()
	if err != nil {
		return err
	}
	target, err := choose(f, cfg, user)
	if err != nil {
		return err
	}

	errOut := f.IOStreams.ErrOut
	if os.Getenv("BB_TOKEN") != "" {
		fmt.Fprintln(errOut, "The value of the BB_TOKEN environment variable is being used for authentication.")
		fmt.Fprintln(errOut, "To have bb manage credentials instead, first clear the value from the environment.")
		return cmdutil.ErrSilent
	}

	cs := f.IOStreams.ColorScheme()
	if err := cfg.Switch(target.ID()); err != nil {
		fmt.Fprintf(errOut, "%s Failed to switch account for %s to %s\n", cs.FailureIcon(), config.Host, cs.Bold(target.String()))
		return err
	}
	fmt.Fprintf(errOut, "%s Switched active account for %s to %s\n", cs.SuccessIcon(), config.Host, cs.Bold(target.String()))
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
	case len(accounts) == 2:
		if accounts[0].Active {
			return accounts[1], nil
		}
		return accounts[0], nil
	case !f.IOStreams.CanPrompt():
		return config.Account{}, errors.New("unable to determine which account to switch to, please specify `--user`")
	}
	options := make([]string, len(accounts))
	for i, a := range accounts {
		options[i] = a.String()
		if a.Active {
			options[i] += " - active"
		}
	}
	i, err := f.Prompter.Select("What account do you want to switch to?", "", options)
	if err != nil {
		return config.Account{}, err
	}
	return accounts[i], nil
}
