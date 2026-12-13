// Package gitcredential is `bb auth git-credential`, the git credential helper.
package gitcredential

import (
	"bufio"
	"fmt"
	"strings"

	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

// Static usernames Bitbucket accepts for git over HTTPS.
const (
	apiTokenUser    = "x-bitbucket-api-token-auth"
	accessTokenUser = "x-token-auth"
)

func NewCmdGitCredential(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:    "git-credential {get|store|erase}",
		Short:  "Implements git credential helper protocol",
		Hidden: true,
		Args:   cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if args[0] != "get" {
				return nil
			}
			wants := map[string]string{}
			scanner := bufio.NewScanner(f.IOStreams.In)
			for scanner.Scan() {
				line := scanner.Text()
				if line == "" {
					break
				}
				if k, v, ok := strings.Cut(line, "="); ok {
					wants[k] = v
				}
			}
			if err := scanner.Err(); err != nil {
				return err
			}
			if wants["protocol"] != "https" || wants["host"] != config.Host {
				return cmdutil.ErrSilent
			}
			cfg, err := f.Config()
			if err != nil {
				return err
			}
			// git only sends the path if `bb auth setup-git` has set useHttpPath.
			workspace, _, _ := strings.Cut(wants["path"], "/")
			creds, err := cfg.CredentialsForWorkspace(workspace)
			if err != nil {
				return cmdutil.ErrSilent
			}
			username := wants["username"]
			if username == "" {
				username = apiTokenUser
				if creds.Email == "" {
					username = accessTokenUser
				}
			}
			out := f.IOStreams.Out
			fmt.Fprintf(out, "protocol=https\nhost=%s\nusername=%s\npassword=%s\n", config.Host, username, creds.Token)
			return nil
		},
	}
}
