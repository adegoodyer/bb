// Package secret is `bb secret`: secured Bitbucket pipeline variables.
package secret

import (
	"fmt"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/pkg/cmd/pipevar"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/cli/go-gh/v2/pkg/tableprinter"
	"github.com/spf13/cobra"
)

func NewCmdSecret(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "secret <command>",
		Short: "Manage Bitbucket Pipelines secrets",
		Long: heredoc.Doc(`
			Secrets are secured Bitbucket pipeline variables: their values can be set but never read back.

			They can be set at repository level (default), workspace level (` + "`--workspace`" + `) or for a
			deployment environment (` + "`--env`" + `).
		`),
		GroupID: "pipelines",
	}
	cmdutil.EnableRepoOverride(cmd, f)
	cmd.AddCommand(newCmdList(f), newCmdSet(f), newCmdDelete(f))
	return cmd
}

func newCmdList(f *cmdutil.Factory) *cobra.Command {
	var scope pipevar.ScopeFlags
	var exporter *cmdutil.Exporter
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List secrets",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := scope.Resolve(cmd.Context(), f)
			if err != nil {
				return err
			}
			vars, err := s.Client.ListVariables(cmd.Context(), s.Path)
			if err != nil {
				return err
			}
			var secrets []cmdutil.Exportable
			for _, v := range vars {
				if v.Secured {
					secrets = append(secrets, pipevar.Export{PipelineVariable: v})
				}
			}
			if exporter != nil {
				return exporter.Write(f.IOStreams, secrets)
			}
			if len(secrets) == 0 {
				return cmdutil.NewNoResultsError("no secrets found in " + s.Label)
			}
			ios := f.IOStreams
			tp := tableprinter.New(ios.Out, ios.IsStdoutTTY(), ios.TerminalWidth())
			tp.AddHeader([]string{"NAME"})
			for _, item := range secrets {
				tp.AddField(item.(pipevar.Export).Key)
				tp.EndRow()
			}
			return tp.Render()
		},
	}
	scope.Add(cmd)
	cmdutil.AddJSONFlags(cmd, &exporter, []string{"name"})
	return cmd
}

func newCmdSet(f *cmdutil.Factory) *cobra.Command {
	var scope pipevar.ScopeFlags
	var body, envFile string
	cmd := &cobra.Command{
		Use:   "set <secret-name>",
		Short: "Create or update secrets",
		Long: heredoc.Doc(`
			Set a value for a secret.

			The value is read from ` + "`--body`" + `, standard input, or a prompt in a terminal. With
			` + "`--env-file`" + `, every KEY=VALUE line of a dotenv file is set.

			Setting an existing plain variable as a secret secures it; its value can then no longer be read.
		`),
		Example: heredoc.Doc(`
			# Paste the secret in the prompt
			$ bb secret set API_KEY

			# Read the secret from a file
			$ bb secret set DEPLOY_KEY < key.pem

			# Set a workspace-level secret
			$ bb secret set NPM_TOKEN --workspace acme --body "$NPM_TOKEN"

			# Set secrets for a deployment environment from a .env file
			$ bb secret set --env Production --env-file .env.production
		`),
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			if envFile == "" && len(args) == 0 {
				return cmdutil.FlagErrorf("must pass name argument")
			}
			s, err := scope.Resolve(ctx, f)
			if err != nil {
				return err
			}
			pairs, err := pipevar.Values(f, args, body, cmd.Flags().Changed("body"), envFile, true)
			if err != nil {
				return err
			}
			existing, err := s.Client.ListVariables(ctx, s.Path)
			if err != nil {
				return err
			}
			cs := f.IOStreams.ColorScheme()
			for _, p := range pairs {
				key, value := p[0], p[1]
				if v := pipevar.Find(existing, key); v != nil {
					if err := s.Client.UpdateVariable(ctx, s.Path, v.UUID, key, value, true); err != nil {
						return err
					}
					if !v.Secured {
						fmt.Fprintf(f.IOStreams.ErrOut, "%s %s was a plain variable; it is now secured and its value can no longer be read\n", cs.WarningIcon(), key)
					}
				} else if err := s.Client.CreateVariable(ctx, s.Path, key, value, true); err != nil {
					return err
				}
				if f.IOStreams.IsStdoutTTY() {
					fmt.Fprintf(f.IOStreams.Out, "%s Set secret %s for %s\n", cs.SuccessIcon(), key, s.Label)
				}
			}
			return nil
		},
	}
	scope.Add(cmd)
	cmd.Flags().StringVarP(&body, "body", "b", "", "The value for the secret (reads from standard input if not specified)")
	cmd.Flags().StringVarP(&envFile, "env-file", "f", "", "Load secret names and values from a dotenv-formatted `file`")
	return cmd
}

func newCmdDelete(f *cmdutil.Factory) *cobra.Command {
	var scope pipevar.ScopeFlags
	cmd := &cobra.Command{
		Use:     "delete <secret-name>",
		Aliases: []string{"remove"},
		Short:   "Delete secrets",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			s, err := scope.Resolve(ctx, f)
			if err != nil {
				return err
			}
			vars, err := s.Client.ListVariables(ctx, s.Path)
			if err != nil {
				return err
			}
			v := pipevar.Find(vars, args[0])
			switch {
			case v == nil:
				return fmt.Errorf("no secret named %s in %s", args[0], s.Label)
			case !v.Secured:
				return fmt.Errorf("%s is a variable, not a secret; use: bb variable delete %s", args[0], args[0])
			}
			if err := s.Client.DeleteVariable(ctx, s.Path, v.UUID); err != nil {
				return err
			}
			if f.IOStreams.IsStdoutTTY() {
				fmt.Fprintf(f.IOStreams.Out, "%s Deleted secret %s from %s\n", f.IOStreams.ColorScheme().SuccessIcon(), args[0], s.Label)
			}
			return nil
		},
	}
	scope.Add(cmd)
	return cmd
}
