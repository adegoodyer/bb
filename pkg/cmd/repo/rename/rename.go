// Package rename is `bb repo rename`.
package rename

import (
	"errors"
	"fmt"
	"strings"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func NewCmdRename(f *cmdutil.Factory) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "rename [<new-name>]",
		Short: "Rename a repository",
		Long: heredoc.Doc(`
			Rename a Bitbucket repository.

			By default, the current repository is renamed and its git remote updated.
			Otherwise, the repository specified with --repo is renamed.

			Bitbucket derives the repository's URL slug from the new name.
			Renaming requires the admin:repository:bitbucket scope.
		`),
		Example: heredoc.Doc(`
			$ bb repo rename gadgets
			$ bb repo rename gadgets -R acme/widgets --yes
		`),
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ios := f.IOStreams
			override := cmd.Flags().Changed("repo")
			if len(args) == 0 && !ios.CanPrompt() {
				return cmdutil.FlagErrorf("new name argument required when not running interactively")
			}
			if len(args) == 1 && override && !yes && !ios.CanPrompt() {
				return cmdutil.FlagErrorf("--yes required when passing a single argument")
			}
			repo, err := f.BaseRepo()
			if err != nil {
				return err
			}

			newName := ""
			if len(args) == 1 {
				newName = args[0]
			} else {
				if newName, err = f.Prompter.Input(fmt.Sprintf("Rename %s to:", repo.FullName()), ""); err != nil {
					return err
				}
			}
			newName = strings.TrimSpace(newName)
			if newName == "" {
				return errors.New("new name can't be blank")
			}
			if override && !yes {
				ok, err := f.Prompter.Confirm(fmt.Sprintf("Rename %s to %s?", repo.FullName(), newName), false)
				if err != nil {
					return err
				}
				if !ok {
					return cmdutil.ErrCancel
				}
			}

			httpClient, err := f.HttpClient(repo.Workspace)
			if err != nil {
				return err
			}
			updated, err := bitbucket.NewClient(httpClient).UpdateRepository(cmd.Context(), repo.Workspace, repo.Name, map[string]any{"name": newName})
			if err != nil {
				return err
			}
			renamed := bbrepo.New(repo.Workspace, updated.Slug)
			cs := ios.ColorScheme()
			if ios.IsStdoutTTY() {
				fmt.Fprintf(ios.Out, "%s Renamed repository %s\n", cs.SuccessIcon(), cs.Bold(renamed.FullName()))
			}

			if !override {
				remote, err := updateRemote(cmd, f, repo, renamed)
				if err != nil {
					fmt.Fprintf(ios.ErrOut, "%s Warning: unable to update remote: %v\n", cs.WarningIcon(), err)
				} else if remote != "" && ios.IsStdoutTTY() {
					fmt.Fprintf(ios.Out, "%s Updated the %q remote\n", cs.SuccessIcon(), remote)
				}
			}
			fmt.Fprintf(ios.ErrOut, "%s Other clones, pipelines and links that use the old URL may need updating\n", cs.WarningIcon())
			return nil
		},
	}
	cmdutil.EnableRepoOverride(cmd, f)
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Skip the confirmation prompt")
	return cmd
}

// updateRemote points the remote for repo at renamed, keeping its protocol,
// and returns the remote's name ("" when no remote matches).
func updateRemote(cmd *cobra.Command, f *cmdutil.Factory, repo, renamed bbrepo.Repo) (string, error) {
	if f.GitClient == nil {
		return "", nil
	}
	remotes, err := cmdutil.BitbucketRemotes(cmd.Context(), f.GitClient)
	if err != nil {
		return "", err
	}
	for _, r := range remotes {
		if !r.Repo.Equal(repo) {
			continue
		}
		protocol := "ssh"
		if u := r.FetchURL; strings.HasPrefix(u, "https://") || strings.HasPrefix(u, "http://") {
			protocol = "https"
		}
		if err := f.GitClient.Run(cmd.Context(), "remote", "set-url", r.Name, renamed.CloneURL(protocol)); err != nil {
			return "", err
		}
		return r.Name, nil
	}
	return "", nil
}
