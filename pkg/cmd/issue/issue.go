// Package issue is a hidden `bb issue` that explains Bitbucket removed its issue tracker.
package issue

import (
	"errors"

	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

var errRemoved = errors.New("Bitbucket Cloud removed its issue tracker on 20 August 2026; track issues in Jira instead") //nolint:staticcheck // proper noun

func NewCmdIssue() *cobra.Command {
	cmd := &cobra.Command{
		Use:                "issue",
		Short:              "Bitbucket Cloud no longer has issues",
		Hidden:             true,
		DisableFlagParsing: true,
		Args:               cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return errRemoved
		},
	}
	cmdutil.DisableAuthCheck(cmd)
	return cmd
}
