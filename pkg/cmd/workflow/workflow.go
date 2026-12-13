// Package workflow is `bb workflow`: the pipelines defined in bitbucket-pipelines.yml.
package workflow

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/bitbucket"
	runshared "github.com/adegoodyer/bb/pkg/cmd/run/shared"
	"github.com/adegoodyer/bb/pkg/cmd/workflow/shared"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/cli/go-gh/v2/pkg/tableprinter"
	"github.com/cli/go-gh/v2/pkg/text"
	"github.com/spf13/cobra"
)

// selectorType is the run list filter value for a definition type.
var selectorType = map[string]string{
	"default": "DEFAULT", "branch": "BRANCH", "tag": "TAG", "pull-request": "PULLREQUESTS", "custom": "CUSTOM",
}

func NewCmdWorkflow(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "workflow <command>",
		Short:   "View details about the pipelines in bitbucket-pipelines.yml",
		Long:    "List, view, and run the pipelines defined in a repository's bitbucket-pipelines.yml.",
		GroupID: "pipelines",
	}
	cmdutil.EnableRepoOverride(cmd, f)
	cmd.AddCommand(newCmdList(f), newCmdView(f), newCmdRun(f))
	return cmd
}

type deps struct {
	f      *cmdutil.Factory
	repo   bbrepo.Repo
	client *bitbucket.Client
}

func setup(f *cmdutil.Factory) (*deps, error) {
	repo, err := f.BaseRepo()
	if err != nil {
		return nil, err
	}
	httpClient, err := f.HttpClient(repo.Workspace)
	if err != nil {
		return nil, err
	}
	return &deps{f: f, repo: repo, client: bitbucket.NewClient(httpClient)}, nil
}

func newCmdList(f *cmdutil.Factory) *cobra.Command {
	var ref string
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List the pipelines in bitbucket-pipelines.yml",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			d, err := setup(f)
			if err != nil {
				return err
			}
			defs, _, err := shared.Load(cmd.Context(), d.client, d.repo, ref)
			if err != nil {
				return err
			}
			ios := f.IOStreams
			tp := tableprinter.New(ios.Out, ios.IsStdoutTTY(), ios.TerminalWidth())
			tp.AddHeader([]string{"NAME", "TYPE"})
			for _, def := range defs {
				tp.AddField(def.Name, tableprinter.WithColor(ios.ColorScheme().Bold))
				tp.AddField(def.Type)
				tp.EndRow()
			}
			return tp.Render()
		},
	}
	cmd.Flags().StringVarP(&ref, "ref", "r", "", "The branch or tag to read bitbucket-pipelines.yml from (default: main branch)")
	return cmd
}

func newCmdView(f *cmdutil.Factory) *cobra.Command {
	var ref string
	var showYAML, web bool
	cmd := &cobra.Command{
		Use:   "view <pipeline>",
		Short: "View the summary of a pipeline",
		Long: heredoc.Doc(`
			View a pipeline's steps and recent runs.

			A pipeline is named as in ` + "`bb workflow list`" + ` (e.g. "custom: deploy") or by its
			pattern alone (e.g. "deploy").
		`),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			d, err := setup(f)
			if err != nil {
				return err
			}
			defs, ref, err := shared.Load(ctx, d.client, d.repo, ref)
			if err != nil {
				return err
			}
			def, err := shared.Find(defs, args[0])
			if err != nil {
				return err
			}
			if web {
				return f.Browser.Browse(fmt.Sprintf("%s/src/%s/%s", d.repo.URL(), ref, shared.File))
			}
			if showYAML {
				y, err := def.YAML()
				if err != nil {
					return err
				}
				fmt.Fprint(f.IOStreams.Out, y)
				return nil
			}
			return printView(ctx, d, def)
		},
	}
	cmd.Flags().StringVarP(&ref, "ref", "r", "", "The branch or tag to read bitbucket-pipelines.yml from")
	cmd.Flags().BoolVarP(&showYAML, "yaml", "y", false, "View the pipeline's YAML")
	cmd.Flags().BoolVarP(&web, "web", "w", false, "Open bitbucket-pipelines.yml in the browser")
	return cmd
}

func printView(ctx context.Context, d *deps, def *shared.Definition) error {
	ios := d.f.IOStreams
	cs := ios.ColorScheme()
	out := ios.Out
	fmt.Fprintf(out, "%s - %s\n", cs.Bold(def.Name), shared.File)
	fmt.Fprintf(out, "Type: %s\n\n", def.Type)
	fmt.Fprintln(out, cs.Bold("STEPS"))
	for _, s := range def.Steps() {
		fmt.Fprintln(out, s)
	}

	q := url.Values{"target.selector.type": {selectorType[def.Type]}}
	if def.Pattern != "" {
		q.Set("target.selector.pattern", def.Pattern)
	}
	runs, err := d.client.ListPipelines(ctx, d.repo.Workspace, d.repo.Name, q, 5, nil)
	if err != nil {
		return err
	}
	fmt.Fprintln(out)
	fmt.Fprintln(out, cs.Bold("Recent runs"))
	if len(runs) == 0 {
		fmt.Fprintln(out, cs.Muted("No runs"))
	}
	isTTY := ios.IsStdoutTTY()
	now := time.Now()
	tp := tableprinter.New(out, isTTY, ios.TerminalWidth())
	tp.AddHeader([]string{"STATUS", "BRANCH", "TRIGGER", "ID", "ELAPSED", "AGE"})
	for i := range runs {
		r := &runs[i]
		status, conclusion := r.GHStatus()
		if isTTY {
			mark, color := runshared.Symbol(cs, status, conclusion)
			tp.AddField(mark, tableprinter.WithColor(color))
		} else {
			tp.AddField(status)
			tp.AddField(conclusion)
		}
		tp.AddField(r.Branch(), tableprinter.WithColor(cs.Cyan))
		tp.AddField(r.Event())
		if isTTY {
			tp.AddField("#" + strconv.Itoa(r.BuildNumber))
		} else {
			tp.AddField(strconv.Itoa(r.BuildNumber))
		}
		tp.AddField(r.Elapsed(now).String())
		if isTTY {
			tp.AddField(text.RelativeTimeAgo(now, r.CreatedOn), tableprinter.WithColor(cs.Muted))
		} else {
			tp.AddField(r.CreatedOn.UTC().Format(time.RFC3339))
		}
		tp.EndRow()
	}
	if len(runs) > 0 {
		if err := tp.Render(); err != nil {
			return err
		}
	}
	filter := def.Pattern
	if filter == "" {
		filter = def.Name
	}
	fmt.Fprintf(out, "\nTo see more runs for this pipeline, try: bb run list --workflow %s\n", filter)
	return nil
}

func newCmdRun(f *cmdutil.Factory) *cobra.Command {
	var ref string
	var fields []string
	cmd := &cobra.Command{
		Use:   "run <custom-pipeline>",
		Short: "Run a custom pipeline",
		Long: heredoc.Doc(`
			Start a custom pipeline (one under ` + "`pipelines: custom:`" + ` in bitbucket-pipelines.yml).

			Pass pipeline variables with ` + "`-f KEY=VALUE`" + `. In a terminal, you are asked for the
			variables the pipeline declares that weren't given; otherwise their defaults are used.
		`),
		Example: heredoc.Doc(`
			$ bb workflow run deploy
			$ bb workflow run deploy --ref release/1.2 -f ENV=production
		`),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runPipeline(cmd.Context(), f, args[0], ref, fields)
		},
	}
	cmd.Flags().StringVarP(&ref, "ref", "r", "", "The branch to run the pipeline on (default: main branch)")
	cmd.Flags().StringArrayVarP(&fields, "field", "f", nil, "Set a pipeline variable in `KEY=VALUE` format")
	cmd.Flags().StringArrayVarP(&fields, "raw-field", "F", nil, "Alias of --field")
	_ = cmd.RegisterFlagCompletionFunc("ref", cmdutil.CompleteBranches(f))
	return cmd
}

func runPipeline(ctx context.Context, f *cmdutil.Factory, name, ref string, fields []string) error {
	d, err := setup(f)
	if err != nil {
		return err
	}
	defs, defRef, err := shared.Load(ctx, d.client, d.repo, "")
	if err != nil {
		return err
	}
	if ref == "" {
		ref = defRef
	}
	customs := shared.Names(defs, "custom")
	def, _ := shared.Find(defs, name)
	switch {
	case def == nil:
		return fmt.Errorf("no custom pipeline named %q; custom pipelines: %s", name, strings.Join(customs, ", "))
	case def.Type != "custom":
		return fmt.Errorf("only custom pipelines can be run manually; custom pipelines: %s", strings.Join(customs, ", "))
	}

	given := map[string]string{}
	var order []string
	for _, kv := range fields {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			return cmdutil.FlagErrorf("field %q requires a value separated by an '=' sign", kv)
		}
		if _, seen := given[k]; !seen {
			order = append(order, k)
		}
		given[k] = v
	}
	var vars []map[string]any
	declared := map[string]bool{}
	for _, v := range def.Variables() {
		declared[v.Name] = true
		value, ok := given[v.Name]
		if !ok {
			value = v.Default
			if f.IOStreams.CanPrompt() {
				if value, err = f.Prompter.Input(v.Name, v.Default); err != nil {
					return err
				}
			}
		}
		vars = append(vars, map[string]any{"key": v.Name, "value": value})
	}
	for _, k := range order {
		if !declared[k] {
			vars = append(vars, map[string]any{"key": k, "value": given[k]})
		}
	}

	body := map[string]any{"target": map[string]any{
		"type": "pipeline_ref_target", "ref_type": "branch", "ref_name": ref,
		"selector": map[string]any{"type": "custom", "pattern": def.Pattern},
	}}
	if len(vars) > 0 {
		body["variables"] = vars
	}
	run, err := d.client.TriggerPipeline(ctx, d.repo.Workspace, d.repo.Name, body)
	if err != nil {
		return err
	}
	ios := f.IOStreams
	if ios.IsStdoutTTY() {
		fmt.Fprintf(ios.Out, "%s Started custom pipeline %s on %s (#%d)\n\nTo see the run, try: bb run view %d\n",
			ios.ColorScheme().SuccessIcon(), def.Pattern, ref, run.BuildNumber, run.BuildNumber)
	} else {
		fmt.Fprintln(ios.Out, bitbucket.RunURL(d.repo.Workspace, d.repo.Name, run.BuildNumber))
	}
	return nil
}
