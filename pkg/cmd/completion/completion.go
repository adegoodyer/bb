// Package completion is `bb completion`.
package completion

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func NewCmdCompletion(f *cmdutil.Factory) *cobra.Command {
	var shell string
	cmd := &cobra.Command{
		Use:   "completion -s <shell>",
		Short: "Generate shell completion scripts",
		Long: heredoc.Doc(`
			Generate shell completion scripts for bb commands.

			When installing bb through a package manager, it's possible that no additional
			shell configuration is necessary to gain completion support.

			Without --shell, the shell is taken from $SHELL.

			### bash

			Add this to your ~/.bashrc:

			    eval "$(bb completion -s bash)"

			### zsh

			Generate a _bb completion script and put it somewhere in your $fpath:

			    bb completion -s zsh > /usr/local/share/zsh/site-functions/_bb

			### fish

			    bb completion -s fish > ~/.config/fish/completions/bb.fish

			### PowerShell

			Add this to your profile:

			    Invoke-Expression -Command $(bb completion -s powershell | Out-String)
		`),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if shell == "" {
				shell = filepath.Base(os.Getenv("SHELL"))
				if shell == "." || shell == "" {
					return cmdutil.FlagErrorf("error: the value for `--shell` is required")
				}
			}
			root := cmd.Root()
			out := f.IOStreams.Out
			switch shell {
			case "bash":
				return root.GenBashCompletionV2(out, true)
			case "zsh":
				return root.GenZshCompletion(out)
			case "fish":
				return root.GenFishCompletion(out, true)
			case "powershell":
				return root.GenPowerShellCompletionWithDesc(out)
			}
			return fmt.Errorf("unsupported shell type %q", shell)
		},
	}
	cmdutil.DisableAuthCheck(cmd)
	cmd.Flags().StringVarP(&shell, "shell", "s", "", "Shell type: {bash|zsh|fish|powershell}")
	_ = cmd.RegisterFlagCompletionFunc("shell", cmdutil.FixedCompletion("bash", "zsh", "fish", "powershell"))
	return cmd
}
