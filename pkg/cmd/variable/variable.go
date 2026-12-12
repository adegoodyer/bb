// Package variable is `bb variable`: plain (unsecured) Bitbucket pipeline variables.
package variable

import (
	"fmt"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/pkg/cmd/pipevar"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/cli/go-gh/v2/pkg/tableprinter"
	"github.com/spf13/cobra"
)

func NewCmdVariable(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "variable <command>",
		Short: "Manage Bitbucket Pipelines variables",
		Long: heredoc.Doc(`
			Variables are plain (unsecured) Bitbucket pipeline variables; for secured ones, see ` + "`bb secret`" + `.

			They can be set at repository level (default), workspace level (` + "`--workspace`" + `) or for a
			deployment environment (` + "`--env`" + `).
		`),
		GroupID: "pipelines",
	}
	cmdutil.EnableRepoOverride(cmd, f)
	cmd.AddCommand(newCmdList(f), newCmdGet(f), newCmdSet(f), newCmdDelete(f))
	return cmd
}

func newCmdList(f *cmdutil.Factory) *cobra.Command {
	var scope pipevar.ScopeFlags
	var exporter *cmdutil.Exporter
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List variables",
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
			var plain []cmdutil.Exportable
			for _, v := range vars {
				if !v.Secured {
					plain = append(plain, pipevar.Export{PipelineVariable: v})
				}
			}
			ios := f.IOStreams
			if exporter != nil {
				return exporter.Write(ios, plain)
			}
			if len(plain) == 0 {
				return cmdutil.NewNoResultsError("no variables found in " + s.Label)
			}
			// The piped table printer writes rows immediately, so add them only now.
			tp := tableprinter.New(ios.Out, ios.IsStdoutTTY(), ios.TerminalWidth())
			tp.AddHeader([]string{"NAME", "VALUE"})
			for _, item := range plain {
				v := item.(pipevar.Export)
				tp.AddField(v.Key)
				tp.AddField(v.Value)
				tp.EndRow()
			}
			return tp.Render()
		},
	}
	scope.Add(cmd)
	cmdutil.AddJSONFlags(cmd, &exporter, []string{"name", "value"})
	return cmd
}

func newCmdGet(f *cmdutil.Factory) *cobra.Command {
	var scope pipevar.ScopeFlags
	cmd := &cobra.Command{
		Use:   "get <variable-name>",
		Short: "Get a variable's value",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := scope.Resolve(cmd.Context(), f)
			if err != nil {
				return err
			}
			vars, err := s.Client.ListVariables(cmd.Context(), s.Path)
			if err != nil {
				return err
			}
			v := pipevar.Find(vars, args[0])
			switch {
			case v == nil:
				return fmt.Errorf("variable %s was not found", args[0])
			case v.Secured:
				return fmt.Errorf("%s is a secret; Bitbucket never returns secret values", args[0])
			}
			fmt.Fprintln(f.IOStreams.Out, v.Value)
			return nil
		},
	}
	scope.Add(cmd)
	return cmd
}

func newCmdSet(f *cmdutil.Factory) *cobra.Command {
	var scope pipevar.ScopeFlags
	var body, envFile string
	cmd := &cobra.Command{
		Use:   "set <variable-name>",
		Short: "Create or update variables",
		Long: heredoc.Doc(`
			Set a value for a variable.

			The value is read from ` + "`--body`" + `, standard input, or a prompt in a terminal. With
			` + "`--env-file`" + `, every KEY=VALUE line of a dotenv file is set.
		`),
		Example: heredoc.Doc(`
			$ bb variable set REGION --body eu-west-1
			$ bb variable set CONFIG < config.json
			$ bb variable set --env Production --env-file .env.production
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
			pairs, err := pipevar.Values(f, args, body, cmd.Flags().Changed("body"), envFile, false)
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
				verb := "Created"
				if v := pipevar.Find(existing, key); v != nil {
					if v.Secured {
						return fmt.Errorf("%s is a secret in %s, and Bitbucket can't make a secret plain again; delete it first with: bb secret delete %s", key, s.Label, key)
					}
					if err := s.Client.UpdateVariable(ctx, s.Path, v.UUID, key, value, false); err != nil {
						return err
					}
					verb = "Updated"
				} else if err := s.Client.CreateVariable(ctx, s.Path, key, value, false); err != nil {
					return err
				}
				if f.IOStreams.IsStdoutTTY() {
					fmt.Fprintf(f.IOStreams.Out, "%s %s variable %s for %s\n", cs.SuccessIcon(), verb, key, s.Label)
				}
			}
			return nil
		},
	}
	scope.Add(cmd)
	cmd.Flags().StringVarP(&body, "body", "b", "", "The value for the variable (reads from standard input if not specified)")
	cmd.Flags().StringVarP(&envFile, "env-file", "f", "", "Load variable names and values from a dotenv-formatted `file`")
	return cmd
}

func newCmdDelete(f *cmdutil.Factory) *cobra.Command {
	var scope pipevar.ScopeFlags
	cmd := &cobra.Command{
		Use:     "delete <variable-name>",
		Aliases: []string{"remove"},
		Short:   "Delete variables",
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
				return fmt.Errorf("variable %s was not found", args[0])
			case v.Secured:
				return fmt.Errorf("%s is a secret, not a variable; use: bb secret delete %s", args[0], args[0])
			}
			if err := s.Client.DeleteVariable(ctx, s.Path, v.UUID); err != nil {
				return err
			}
			if f.IOStreams.IsStdoutTTY() {
				fmt.Fprintf(f.IOStreams.Out, "%s Deleted variable %s from %s\n", f.IOStreams.ColorScheme().SuccessIcon(), args[0], s.Label)
			}
			return nil
		},
	}
	scope.Add(cmd)
	return cmd
}
