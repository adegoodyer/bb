package cmdutil

import (
	"errors"

	"github.com/adegoodyer/bb/internal/config"
	"github.com/spf13/cobra"
)

const skipAuthCheckAnnotation = "skipAuthCheck"

// DisableAuthCheck marks cmd (and its subcommands) as runnable without credentials.
func DisableAuthCheck(cmd *cobra.Command) {
	if cmd.Annotations == nil {
		cmd.Annotations = map[string]string{}
	}
	cmd.Annotations[skipAuthCheckAnnotation] = "true"
}

func IsAuthCheckEnabled(cmd *cobra.Command) bool {
	switch cmd.Name() {
	case "help", cobra.ShellCompRequestCmd, cobra.ShellCompNoDescRequestCmd:
		return false
	}
	for c := cmd; c != nil; c = c.Parent() {
		if c.Annotations[skipAuthCheckAnnotation] == "true" || (c.Name() == "completion" && c.Parent() != nil && !c.Parent().HasParent()) {
			return false
		}
	}
	return true
}

var authHelp = "To get started with bb, please run:  bb auth login\n" +
	"Alternatively, populate the BB_TOKEN environment variable with a Bitbucket API token (and BB_EMAIL with its Atlassian account email)."

// CheckAuth returns an AuthError when no credentials are available.
func CheckAuth(cfg *config.Config) error {
	if _, err := cfg.Credentials(); errors.Is(err, config.ErrNotLoggedIn) {
		return NewAuthError(errors.New(authHelp))
	}
	return nil
}
