package gist

import (
	"fmt"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func newCmdDelete(f *cmdutil.Factory) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete {<id> | <url>}",
		Short: "Delete a snippet",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !yes && !f.IOStreams.CanPrompt() {
				return cmdutil.FlagErrorf("--yes required when not running interactively")
			}
			ctx := cmd.Context()
			r, err := parseRef(f, args[0])
			if err != nil {
				return err
			}
			c, err := client(f, r.Workspace)
			if err != nil {
				return err
			}
			s, err := c.GetSnippet(ctx, r.Workspace, r.ID)
			if err != nil {
				return err
			}
			name := title(s)
			if !yes {
				ok, err := f.Prompter.Confirm(fmt.Sprintf("Delete %q gist?", name), false)
				if err != nil {
					return err
				}
				if !ok {
					return cmdutil.ErrCancel
				}
			}
			if err := c.DeleteSnippet(ctx, r.Workspace, r.ID); err != nil {
				return err
			}
			if f.IOStreams.IsStdoutTTY() {
				fmt.Fprintf(f.IOStreams.Out, "%s Gist %q deleted\n", f.IOStreams.ColorScheme().SuccessIcon(), name)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "Confirm deletion without prompting")
	return cmd
}

func newCmdClone(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "clone {<id> | <url>} [<directory>] [-- <gitflags>...]",
		Short: "Clone a snippet locally",
		Long: heredoc.Doc(`
			Clone a snippet locally; snippets are git repositories.

			The directory defaults to the snippet's ID. Pass additional ` + "`git clone`" + ` flags after ` + "`--`" + `.
		`),
		Args: func(cmd *cobra.Command, args []string) error {
			n := len(args)
			if dash := cmd.ArgsLenAtDash(); dash >= 0 {
				n = dash
			}
			if n < 1 || n > 2 {
				return cmdutil.FlagErrorf("expected a snippet ID or URL and an optional directory")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			positional, gitArgs := args, []string(nil)
			if dash := cmd.ArgsLenAtDash(); dash >= 0 {
				positional, gitArgs = args[:dash], args[dash:]
			}
			ctx := cmd.Context()
			r, err := parseRef(f, positional[0])
			if err != nil {
				return err
			}
			c, err := client(f, r.Workspace)
			if err != nil {
				return err
			}
			s, err := c.GetSnippet(ctx, r.Workspace, r.ID)
			if err != nil {
				return err
			}
			protocol := "https"
			if cfg, err := f.Config(); err == nil {
				protocol = cfg.Get("git_protocol")
			}
			cloneURL := s.CloneURL(protocol)
			if cloneURL == "" {
				cloneURL = s.CloneURL("https")
			}
			dir := r.ID
			if len(positional) > 1 {
				dir = positional[1]
			}
			_, err = f.GitClient.Clone(ctx, cloneURL, dir, gitArgs)
			return err
		},
	}
}
