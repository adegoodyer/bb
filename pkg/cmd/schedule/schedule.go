// Package schedule is `bb schedule`: pipelines that run at set times.
package schedule

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/internal/cron"
	workflowshared "github.com/adegoodyer/bb/pkg/cmd/workflow/shared"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/cli/go-gh/v2/pkg/tableprinter"
	"github.com/spf13/cobra"
)

var fields = []string{"branch", "createdAt", "cron", "cronPattern", "enabled", "id", "pipeline", "updatedAt"}

func NewCmdSchedule(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "schedule <command>",
		Short: "Manage pipeline schedules",
		Long: heredoc.Doc(`
			Run pipelines at set times.

			Schedules are kept by Bitbucket, not in bitbucket-pipelines.yml. To see the runs they
			started, use ` + "`bb run list --event schedule`" + `.
		`),
		GroupID: "pipelines",
	}
	cmdutil.EnableRepoOverride(cmd, f)
	cmd.AddCommand(newCmdList(f), newCmdCreate(f), newCmdEnable(f, true), newCmdEnable(f, false), newCmdDelete(f))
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

type export struct{ bitbucket.PipelineSchedule }

func (s export) ExportData(fs []string) map[string]any {
	data := map[string]any{}
	for _, f := range fs {
		switch f {
		case "branch":
			data[f] = s.Target.RefName
		case "createdAt":
			data[f] = s.CreatedOn.UTC().Format(time.RFC3339)
		case "cron":
			data[f] = cron.FromQuartz(s.CronPattern)
		case "cronPattern":
			data[f] = s.CronPattern
		case "enabled":
			data[f] = s.Enabled
		case "id":
			data[f] = displayID(s.UUID)
		case "pipeline":
			data[f] = s.Name()
		case "updatedAt":
			data[f] = s.UpdatedOn.UTC().Format(time.RFC3339)
		}
	}
	return data
}

// displayID drops a UUID's braces so it's easy to copy.
func displayID(uuid string) string { return strings.Trim(uuid, "{}") }

// shortID is enough of an ID to tell schedules apart on screen; see find.
func shortID(uuid string) string {
	id, _, _ := strings.Cut(displayID(uuid), "-")
	return id
}

func describe(s *bitbucket.PipelineSchedule) string {
	return fmt.Sprintf("%s on %s", s.Name(), s.Target.RefName)
}

func newCmdList(f *cmdutil.Factory) *cobra.Command {
	var exporter *cmdutil.Exporter
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List pipeline schedules",
		Long: heredoc.Doc(`
			List a repository's pipeline schedules.

			Times are in UTC. A schedule that ordinary cron can't express, such as the last day of
			the month, is shown as Bitbucket's own Quartz expression.
		`),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			d, err := setup(f)
			if err != nil {
				return err
			}
			schedules, err := d.client.ListSchedules(cmd.Context(), d.repo.Workspace, d.repo.Name)
			if err != nil {
				return err
			}
			if exporter != nil {
				items := make([]cmdutil.Exportable, len(schedules))
				for i := range schedules {
					items[i] = export{schedules[i]}
				}
				return exporter.Write(f.IOStreams, items)
			}
			if len(schedules) == 0 {
				return cmdutil.NewNoResultsError("no schedules found in " + d.repo.FullName())
			}
			ios := f.IOStreams
			cs := ios.ColorScheme()
			isTTY := ios.IsStdoutTTY()
			tp := tableprinter.New(ios.Out, isTTY, ios.TerminalWidth())
			tp.AddHeader([]string{"ID", "PIPELINE", "BRANCH", "CRON (UTC)", "STATUS"})
			for i := range schedules {
				s := &schedules[i]
				id := displayID(s.UUID)
				if isTTY {
					id = shortID(s.UUID)
				}
				tp.AddField(id)
				tp.AddField(s.Name(), tableprinter.WithColor(cs.Bold))
				tp.AddField(s.Target.RefName, tableprinter.WithColor(cs.Cyan))
				tp.AddField(cron.FromQuartz(s.CronPattern))
				if s.Enabled {
					tp.AddField("enabled", tableprinter.WithColor(cs.Green))
				} else {
					tp.AddField("disabled", tableprinter.WithColor(cs.Muted))
				}
				tp.EndRow()
			}
			return tp.Render()
		},
	}
	cmdutil.AddJSONFlags(cmd, &exporter, fields)
	return cmd
}

func newCmdCreate(f *cmdutil.Factory) *cobra.Command {
	var cronExpr, ref string
	var disabled bool
	cmd := &cobra.Command{
		Use:   "create <pipeline> --cron <expression>",
		Short: "Create a pipeline schedule",
		Long: heredoc.Docf(`
			Run a pipeline at set times.

			A pipeline is named as in %[1]sbb workflow list%[1]s (e.g. "custom: deploy") or by its pattern
			alone (e.g. "deploy"). Pipelines for tags and pull requests can't be scheduled.

			%[1]s--cron%[1]s takes the usual five fields, in UTC: minute, hour, day of month, month and day
			of week. Bitbucket's own format, Quartz, also works: six or seven fields, starting with
			seconds.

			A schedule can't set variables, so the pipeline's defaults are used. Bitbucket can't
			change a schedule's times either: delete it and create another.
		`, "`"),
		Example: heredoc.Doc(`
			# Run a custom pipeline at 03:00 every day
			$ bb schedule create nightly --cron "0 3 * * *"

			# Run it at 18:30 from Monday to Friday, on another branch
			$ bb schedule create nightly --cron "30 18 * * 1-5" --ref develop

			# Run the default pipeline at 09:00 on the last day of each month
			$ bb schedule create default --cron "0 0 9 L * ? *"
		`),
		Args: cmdutil.ExactArgs(1, "pipeline name required; see: bb workflow list"),
		RunE: func(cmd *cobra.Command, args []string) error {
			if cronExpr == "" {
				return cmdutil.FlagErrorf("`--cron` is required")
			}
			pattern, err := cron.ToQuartz(cronExpr)
			if err != nil {
				return cmdutil.FlagErrorf("invalid argument %q for \"--cron\" flag: %v", cronExpr, err)
			}
			d, err := setup(f)
			if err != nil {
				return err
			}
			return d.create(cmd.Context(), args[0], ref, pattern, !disabled)
		},
	}
	fl := cmd.Flags()
	fl.StringVar(&cronExpr, "cron", "", "When to run, as a cron `expression` in UTC")
	fl.StringVarP(&ref, "ref", "r", "", "The branch to run the pipeline on (default: main branch)")
	fl.BoolVar(&disabled, "disabled", false, "Create the schedule without turning it on")
	_ = cmd.RegisterFlagCompletionFunc("ref", cmdutil.CompleteBranches(f))
	return cmd
}

func (d *deps) create(ctx context.Context, name, ref, pattern string, enabled bool) error {
	// Bitbucket accepts pipelines and branches that don't exist, and then never runs them.
	defs, branch, err := workflowshared.Load(ctx, d.client, d.repo, ref)
	if err != nil {
		return err
	}
	def, err := workflowshared.Find(defs, name)
	if err != nil {
		return err
	}
	selector := bitbucket.PipelineSelector{Type: def.Type, Pattern: def.Pattern}
	switch def.Type {
	case "default", "custom":
	case "branch":
		selector.Type = "branches"
		if ref == "" && def.Pattern != branch {
			return cmdutil.FlagErrorf("`--ref` is required for %s", def.Name)
		}
	default:
		return fmt.Errorf("%s can't be scheduled: only default, branch and custom pipelines can", def.Name)
	}

	s, err := d.client.CreateSchedule(ctx, d.repo.Workspace, d.repo.Name, pattern, enabled, bitbucket.ScheduleTarget{
		Type: "pipeline_ref_target", RefType: "branch", RefName: branch, Selector: selector,
	})
	if err != nil {
		var httpErr *bitbucket.HTTPError
		if errors.As(err, &httpErr) && strings.Contains(httpErr.Detail, "CRON expression") {
			return fmt.Errorf("Bitbucket rejected the schedule: %q isn't a valid Quartz expression", pattern) //nolint:staticcheck // a name
		}
		return err
	}

	ios := d.f.IOStreams
	cs := ios.ColorScheme()
	if vars := def.Variables(); len(vars) > 0 {
		names := make([]string, len(vars))
		for i, v := range vars {
			names[i] = v.Name
		}
		fmt.Fprintf(ios.ErrOut, "%s Schedules can't set variables; using the defaults of %s\n", cs.WarningIcon(), strings.Join(names, ", "))
	}
	if !ios.IsStdoutTTY() {
		fmt.Fprintln(ios.Out, displayID(s.UUID))
		return nil
	}
	fmt.Fprintf(ios.Out, "%s Created schedule %s for %s: %s (UTC)\n", cs.SuccessIcon(), shortID(s.UUID), describe(s), cron.FromQuartz(s.CronPattern))
	if !s.Enabled {
		fmt.Fprintf(ios.Out, "It's disabled; to turn it on, run: bb schedule enable %s\n", shortID(s.UUID))
	}
	return nil
}

func newCmdEnable(f *cmdutil.Factory, enable bool) *cobra.Command {
	verb, done, long := "enable", "Enabled", "Turn a pipeline schedule back on."
	if !enable {
		verb, done, long = "disable", "Disabled", "Turn a pipeline schedule off without deleting it."
	}
	return &cobra.Command{
		Use:   verb + " [<id>]",
		Short: strings.ToUpper(verb[:1]) + verb[1:] + " a pipeline schedule",
		Long:  long + "\n\n" + idHelp,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			d, s, err := fromArgs(cmd.Context(), f, args)
			if err != nil {
				return err
			}
			if err := d.client.EnableSchedule(cmd.Context(), d.repo.Workspace, d.repo.Name, s.UUID, enable); err != nil {
				return err
			}
			if ios := f.IOStreams; ios.IsStdoutTTY() {
				fmt.Fprintf(ios.Out, "%s %s schedule %s for %s\n", ios.ColorScheme().SuccessIcon(), done, shortID(s.UUID), describe(s))
			}
			return nil
		},
	}
}

func newCmdDelete(f *cmdutil.Factory) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete [<id>]",
		Short: "Delete a pipeline schedule",
		Long:  "Delete a pipeline schedule. Runs it has already started aren't affected.\n\n" + idHelp,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ios := f.IOStreams
			if !yes && !ios.CanPrompt() {
				return cmdutil.FlagErrorf("--yes required when not running interactively")
			}
			d, s, err := fromArgs(cmd.Context(), f, args)
			if err != nil {
				return err
			}
			if !yes {
				ok, err := f.Prompter.Confirm(fmt.Sprintf("Delete the schedule for %s (%s)?", describe(s), cron.FromQuartz(s.CronPattern)), false)
				if err != nil {
					return err
				}
				if !ok {
					return cmdutil.ErrCancel
				}
			}
			if err := d.client.DeleteSchedule(cmd.Context(), d.repo.Workspace, d.repo.Name, s.UUID); err != nil {
				return err
			}
			if ios.IsStdoutTTY() {
				fmt.Fprintf(ios.Out, "%s Deleted schedule %s for %s\n", ios.ColorScheme().SuccessIcon(), shortID(s.UUID), describe(s))
			}
			return nil
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Skip the confirmation prompt")
	return cmd
}

const idHelp = "Give the schedule's ID, or the start of it, as shown by `bb schedule list`. Without one,\nyou are asked to pick a schedule."

// fromArgs finds the schedule named on the command line, or asks for one.
func fromArgs(ctx context.Context, f *cmdutil.Factory, args []string) (*deps, *bitbucket.PipelineSchedule, error) {
	if len(args) == 0 && !f.IOStreams.CanPrompt() {
		return nil, nil, cmdutil.FlagErrorf("schedule ID required when not running interactively")
	}
	d, err := setup(f)
	if err != nil {
		return nil, nil, err
	}
	var s *bitbucket.PipelineSchedule
	if len(args) == 0 {
		s, err = d.choose(ctx)
	} else {
		s, err = d.find(ctx, args[0])
	}
	return d, s, err
}

func (d *deps) choose(ctx context.Context) (*bitbucket.PipelineSchedule, error) {
	all, err := d.client.ListSchedules(ctx, d.repo.Workspace, d.repo.Name)
	if err != nil {
		return nil, err
	}
	if len(all) == 0 {
		return nil, fmt.Errorf("no schedules found in %s", d.repo.FullName())
	}
	options := make([]string, len(all))
	for i := range all {
		status := "enabled"
		if !all[i].Enabled {
			status = "disabled"
		}
		options[i] = fmt.Sprintf("%s: %s [%s] %s", describe(&all[i]), cron.FromQuartz(all[i].CronPattern), status, shortID(all[i].UUID))
	}
	i, err := d.f.Prompter.Select("Select a schedule", options[0], options)
	if err != nil {
		return nil, err
	}
	return &all[i], nil
}

var fullID = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)

// find looks a schedule up by its ID, or by the start of it.
func (d *deps) find(ctx context.Context, arg string) (*bitbucket.PipelineSchedule, error) {
	id := strings.ToLower(displayID(arg))
	notFound := fmt.Errorf("no schedule with ID %s in %s", arg, d.repo.FullName())
	if id == "" {
		return nil, notFound
	}
	if fullID.MatchString(id) {
		// The list lags a few seconds behind changes, so a full ID is fetched directly.
		s, err := d.client.GetSchedule(ctx, d.repo.Workspace, d.repo.Name, "{"+id+"}")
		var httpErr *bitbucket.HTTPError
		if errors.As(err, &httpErr) && (httpErr.StatusCode == http.StatusNotFound || httpErr.StatusCode == http.StatusBadRequest) {
			return nil, notFound // Bitbucket answers 400 for an unknown ID
		}
		return s, err
	}
	all, err := d.client.ListSchedules(ctx, d.repo.Workspace, d.repo.Name)
	if err != nil {
		return nil, err
	}
	var found *bitbucket.PipelineSchedule
	for i := range all {
		if !strings.HasPrefix(displayID(all[i].UUID), id) {
			continue
		}
		if found != nil {
			return nil, fmt.Errorf("more than one schedule's ID starts with %s; give more of it", arg)
		}
		found = &all[i]
	}
	if found == nil {
		return nil, notFound
	}
	return found, nil
}
