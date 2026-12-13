// Package list is `bb run list`.
package list

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/pkg/cmd/pr/shared"
	runshared "github.com/adegoodyer/bb/pkg/cmd/run/shared"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/iostreams"
	"github.com/cli/go-gh/v2/pkg/tableprinter"
	"github.com/cli/go-gh/v2/pkg/text"
	"github.com/spf13/cobra"
)

// statusFilters maps gh's --status values to Bitbucket's status filter; "completed" has no
// single Bitbucket equivalent and is filtered locally.
var statusFilters = map[string]string{
	"queued": "PENDING", "in_progress": "BUILDING", "success": "PASSED",
	"failure": "FAILED", "cancelled": "STOPPED", "completed": "",
}

type Options struct {
	IO         *iostreams.IOStreams
	HttpClient func(workspace string) (*http.Client, error)
	BaseRepo   func() (bbrepo.Repo, error)
	Now        func() time.Time

	Limit    int
	Branch   string
	Status   string
	User     string
	Workflow string
	Event    string
	Commit   string
	Created  string
	Exporter *cmdutil.Exporter

	created dateRange // Created, parsed
}

func NewCmdList(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{IO: f.IOStreams, HttpClient: f.HttpClient, BaseRepo: f.BaseRepo, Now: time.Now}
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List recent pipeline runs",
		Long: heredoc.Docf(`
			List recent Bitbucket Pipelines runs, newest first.

			The PIPELINE column is the pipeline definition that ran, e.g. "default",
			"branches: main" or "custom: deploy".

			%[1]s--created%[1]s takes a date, a comparison or a range. Dates are whole days in UTC; for
			part of a day, give times such as 2026-12-01T10:00:00Z. Quote comparisons, as < and >
			mean something to the shell.
		`, "`"),
		Example: heredoc.Doc(`
			# List runs of the main branch that failed
			$ bb run list --branch main --status failure

			# List runs created on one day
			$ bb run list --created 2026-12-01

			# List runs created since a date
			$ bb run list --created ">=2026-12-01"

			# List runs created between two dates, including both
			$ bb run list --created 2026-12-01..2026-12-13
		`),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if opts.Limit < 1 {
				return cmdutil.FlagErrorf("invalid limit: %d", opts.Limit)
			}
			if _, ok := statusFilters[opts.Status]; opts.Status != "" && !ok {
				return cmdutil.FlagErrorf("invalid argument %q for \"-s, --status\" flag: valid values are {queued|in_progress|completed|success|failure|cancelled}", opts.Status)
			}
			if cmd.Flags().Changed("created") {
				r, err := parseCreated(opts.Created)
				if err != nil {
					return cmdutil.FlagErrorf("invalid argument %q for \"--created\" flag: %v", opts.Created, err)
				}
				opts.created = r
			}
			if runF != nil {
				return runF(opts)
			}
			return listRun(cmd.Context(), opts)
		},
	}
	fl := cmd.Flags()
	fl.IntVarP(&opts.Limit, "limit", "L", 20, "Maximum number of runs to fetch")
	fl.StringVarP(&opts.Branch, "branch", "b", "", "Filter runs by branch")
	fl.StringVarP(&opts.Status, "status", "s", "", "Filter runs by status: {queued|in_progress|completed|success|failure|cancelled}")
	fl.StringVarP(&opts.User, "user", "u", "", "Filter runs by the user who triggered them (\"@me\", nickname, display name or {uuid})")
	fl.StringVarP(&opts.Workflow, "workflow", "w", "", "Filter runs by pipeline name (e.g. a custom pipeline or branch pattern)")
	fl.StringVarP(&opts.Event, "event", "e", "", "Filter runs by trigger: {push|manual|schedule}")
	fl.StringVarP(&opts.Commit, "commit", "c", "", "Filter runs by the `SHA` of the commit")
	fl.StringVar(&opts.Created, "created", "", "Filter runs by the `date` they were created")
	cmdutil.AddJSONFlags(cmd, &opts.Exporter, bitbucket.RunFields)
	_ = cmd.RegisterFlagCompletionFunc("status", cmdutil.FixedCompletion("queued", "in_progress", "completed", "success", "failure", "cancelled"))
	_ = cmd.RegisterFlagCompletionFunc("event", cmdutil.FixedCompletion("push", "manual", "schedule"))
	_ = cmd.RegisterFlagCompletionFunc("branch", cmdutil.CompleteBranches(f))
	return cmd
}

func listRun(ctx context.Context, opts *Options) error {
	repo, err := opts.BaseRepo()
	if err != nil {
		return err
	}
	httpClient, err := opts.HttpClient(repo.Workspace)
	if err != nil {
		return err
	}
	client := bitbucket.NewClient(httpClient)

	q := url.Values{}
	set := func(k, v string) {
		if v != "" {
			q.Set(k, v)
		}
	}
	set("target.branch", opts.Branch)
	set("status", statusFilters[opts.Status])
	set("target.selector.pattern", opts.Workflow)
	event := strings.ToUpper(opts.Event)
	if event == "SCHEDULE" { // what runs report, but not what the filter takes
		event = "SCHEDULED"
	}
	set("trigger_type", event)
	set("target.commit.hash", opts.Commit)
	if opts.User != "" {
		u, err := shared.ResolveUser(ctx, client, repo.Workspace, opts.User)
		if err != nil {
			return err
		}
		q.Set("creator.uuid", u.UUID)
	}
	// Bitbucket can only filter created_on by an exact time.
	var keep func(*bitbucket.Pipeline) (ok, more bool)
	if completed := opts.Status == "completed"; completed || opts.created != (dateRange{}) {
		keep = func(p *bitbucket.Pipeline) (ok, more bool) {
			return opts.created.contains(p.CreatedOn) && (!completed || p.State.Name == "COMPLETED"), !opts.created.before(p.CreatedOn)
		}
	}

	runs, err := client.ListPipelines(ctx, repo.Workspace, repo.Name, q, opts.Limit, keep)
	if err != nil {
		return err
	}
	if opts.Exporter != nil {
		items := make([]cmdutil.Exportable, len(runs))
		for i := range runs {
			items[i] = bitbucket.PipelineExport{Pipeline: &runs[i], Workspace: repo.Workspace, Slug: repo.Name}
		}
		return opts.Exporter.Write(opts.IO, items)
	}
	if len(runs) == 0 {
		return cmdutil.NewNoResultsError("no runs found")
	}

	isTTY := opts.IO.IsStdoutTTY()
	cs := opts.IO.ColorScheme()
	now := opts.Now()
	tp := tableprinter.New(opts.IO.Out, isTTY, opts.IO.TerminalWidth())
	tp.AddHeader([]string{"STATUS", "PIPELINE", "BRANCH", "TRIGGER", "ID", "ELAPSED", "AGE"})
	for i := range runs {
		r := &runs[i]
		status, conclusion := r.GHStatus()
		elapsed := r.Elapsed(now).String()
		if isTTY {
			mark, color := runshared.Symbol(cs, status, conclusion)
			tp.AddField(mark, tableprinter.WithColor(color))
		} else {
			tp.AddField(status)
			tp.AddField(conclusion)
		}
		tp.AddField(r.Name(), tableprinter.WithColor(cs.Bold))
		tp.AddField(r.Branch(), tableprinter.WithColor(cs.Cyan))
		tp.AddField(r.Event())
		if isTTY {
			tp.AddField("#" + strconv.Itoa(r.BuildNumber))
			tp.AddField(elapsed)
			tp.AddField(text.RelativeTimeAgo(now, r.CreatedOn), tableprinter.WithColor(cs.Muted))
		} else {
			tp.AddField(strconv.Itoa(r.BuildNumber))
			tp.AddField(elapsed)
			tp.AddField(r.CreatedOn.UTC().Format(time.RFC3339))
		}
		tp.EndRow()
	}
	return tp.Render()
}
