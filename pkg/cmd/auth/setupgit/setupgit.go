// Package setupgit is `bb auth setup-git`.
package setupgit

import (
	"errors"
	"strings"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func NewCmdSetupGit(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "setup-git",
		Short: "Setup git with bb",
		Long: heredoc.Doc(`
			Configure git to use bb as the credential helper for bitbucket.org, so git over
			HTTPS uses the token bb is logged in with.

			With several accounts, git uses the one that belongs to the repository's workspace.

			This replaces any other credential helper configured for https://bitbucket.org
			in your global git config.
		`),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := f.Config()
			if err != nil {
				return err
			}
			if _, err := cfg.Credentials(); errors.Is(err, config.ErrNotLoggedIn) {
				return errors.New("You are not logged into Bitbucket. To log in, run: bb auth login") //nolint:staticcheck // user-facing, worded as gh
			}
			section := "credential.https://" + config.Host
			key := section + ".helper"
			ctx := cmd.Context()
			// Without this git leaves out the repository, which decides the account.
			if err := f.GitClient.ReplaceGlobalConfig(ctx, section+".useHttpPath", "true"); err != nil {
				return err
			}
			// An empty helper first clears helpers inherited from broader config, as gh does.
			if err := f.GitClient.ReplaceGlobalConfig(ctx, key, ""); err != nil {
				return err
			}
			return f.GitClient.AddGlobalConfig(ctx, key, "!"+shellQuote(f.Executable())+" auth git-credential")
		},
	}
}

func shellQuote(s string) string {
	if strings.ContainsAny(s, " '\"\\$`!*?[](){};&|<>~#\t") {
		return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
	}
	return s
}
