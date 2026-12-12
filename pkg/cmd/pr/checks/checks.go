// Package checks is `bb pr checks`.
package checks

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/pkg/cmd/pr/shared"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/iostreams"
	"github.com/cli/go-gh/v2/pkg/tableprinter"
	"github.com/spf13/cobra"
)

var fields = []string{"bucket", "completedAt", "description", "key", "link", "name", "startedAt", "state"}

type Options struct {
	shared.Deps
	Browser cmdutil.Browser
	Now     func() time.Time

	Selector string
	Watch    bool
	Interval int
	FailFast bool
	Web      bool
	Exporter *cmdutil.Exporter
}

func NewCmdChecks(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Deps: shared.NewDeps(f), Browser: f.Browser, Now: time.Now}
	cmd := &cobra.Command{
		Use:   "checks [<number> | <url> | <branch>]",
		Short: "Show CI status for a single pull request",
		Long: heredoc.Doc(`
			Show the build statuses reported for a pull request's latest commit.

			Without an argument, the pull request that belongs to the current branch
			is selected.

			Exits with code 1 if a check failed and 8 if checks are still pending.
		`),
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: shared.CompletePRs(f),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				opts.Selector = args[0]
			}
			if opts.FailFast && !opts.Watch {
				return cmdutil.FlagErrorf("cannot use `--fail-fast` flag without `--watch` flag")
			}
			if opts.Watch && cmd.Flags().Changed("json") {
				return cmdutil.FlagErrorf("cannot use `--watch` with `--json` flag")
			}
			if opts.Interval < 0 {
				return cmdutil.FlagErrorf("invalid interval: %d", opts.Interval)
			}
			if runF != nil {
				return runF(opts)
			}
			return checksRun(cmd.Context(), opts)
		},
	}
	fl := cmd.Flags()
	fl.BoolVar(&opts.Watch, "watch", false, "Watch checks until they finish")
	fl.IntVarP(&opts.Interval, "interval", "i", 10, "Refresh interval in seconds in watch mode")
	fl.BoolVar(&opts.FailFast, "fail-fast", false, "Exit watch mode on first check failure")
	fl.BoolVarP(&opts.Web, "web", "w", false, "Open the web browser to show details about checks")
	cmdutil.AddJSONFlags(cmd, &opts.Exporter, fields)
	return cmd
}

type check struct{ bitbucket.CommitStatus }

// bucket is gh's grouping: pass, fail, pending, cancel.
func (c check) bucket() string {
	switch c.State {
	case "SUCCESSFUL":
		return "pass"
	case "FAILED":
		return "fail"
	case "STOPPED":
		return "cancel"
	}
	return "pending"
}

func (c check) ExportData(fs []string) map[string]any {
	ghState := map[string]string{"SUCCESSFUL": "SUCCESS", "FAILED": "FAILURE", "STOPPED": "CANCELLED", "INPROGRESS": "IN_PROGRESS"}[c.State]
	data := map[string]any{}
	for _, f := range fs {
		switch f {
		case "bucket":
			data[f] = c.bucket()
		case "completedAt":
			if c.State == "INPROGRESS" {
				data[f] = nil
			} else {
				data[f] = c.UpdatedOn.UTC().Format(time.RFC3339)
			}
		case "description":
			data[f] = c.Description
		case "key":
			data[f] = c.Key
		case "link":
			data[f] = c.URL
		case "name":
			data[f] = c.Name
		case "startedAt":
			data[f] = c.CreatedOn.UTC().Format(time.RFC3339)
		case "state":
			data[f] = ghState
		}
	}
	return data
}

func checksRun(ctx context.Context, opts *Options) error {
	client, pr, repo, err := opts.Find(ctx, opts.Selector)
	if err != nil {
		return err
	}
	if opts.Web {
		u := pr.Links.HTML.Href
		if opts.IO.IsStderrTTY() {
			fmt.Fprintf(opts.IO.ErrOut, "Opening %s in your browser.\n", strings.TrimPrefix(u, "https://"))
		}
		return opts.Browser.Browse(u)
	}

	for first := true; ; first = false {
		statuses, err := client.PullRequestStatuses(ctx, repo.Workspace, repo.Name, pr.ID)
		if err != nil {
			return err
		}
		if len(statuses) == 0 {
			return fmt.Errorf("no checks reported on the '%s' branch", pr.Source.Branch.Name)
		}
		checks := make([]check, len(statuses))
		for i, s := range statuses {
			checks[i] = check{s}
		}
		sortChecks(checks)
		counts := map[string]int{}
		for _, c := range checks {
			counts[c.bucket()]++
		}

		if opts.Exporter != nil {
			items := make([]cmdutil.Exportable, len(checks))
			for i := range checks {
				items[i] = checks[i]
			}
			// As in gh, --json reports the checks and exits 0 whatever their state.
			return opts.Exporter.Write(opts.IO, items)
		} else {
			if opts.Watch && !first && opts.IO.IsStdoutTTY() {
				fmt.Fprint(opts.IO.Out, "\x1b[H\x1b[2J")
			}
			if err := render(opts, checks, counts); err != nil {
				return err
			}
		}

		done := counts["pending"] == 0 || (opts.FailFast && counts["fail"] > 0)
		if !opts.Watch || done {
			switch {
			case counts["fail"] > 0:
				return cmdutil.ErrSilent
			case counts["pending"] > 0:
				return cmdutil.ErrPending
			}
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(opts.Interval) * time.Second):
		}
	}
}

func sortChecks(checks []check) {
	order := map[string]int{"fail": 0, "pending": 1, "cancel": 2, "pass": 3}
	sort.SliceStable(checks, func(i, j int) bool {
		bi, bj := order[checks[i].bucket()], order[checks[j].bucket()]
		if bi != bj {
			return bi < bj
		}
		return checks[i].Name < checks[j].Name
	})
}

func (o *Options) elapsed(c check) string {
	end := c.UpdatedOn
	if c.State == "INPROGRESS" {
		end = o.Now()
	}
	d := end.Sub(c.CreatedOn).Round(time.Second)
	if d < 0 {
		d = 0
	}
	return d.String()
}

func render(opts *Options, checks []check, counts map[string]int) error {
	cs := opts.IO.ColorScheme()
	isTTY := opts.IO.IsStdoutTTY()
	out := opts.IO.Out
	if isTTY {
		summary := cs.Bold("All checks were successful")
		switch {
		case counts["fail"] > 0 || counts["cancel"] > 0:
			summary = cs.Bold("Some checks were not successful")
		case counts["pending"] > 0:
			summary = cs.Bold("Some checks are still pending")
		}
		fmt.Fprintln(out, summary)
		fmt.Fprintf(out, "%d cancelled, %d failing, %d successful, 0 skipped, and %d pending checks\n\n",
			counts["cancel"], counts["fail"], counts["pass"], counts["pending"])
	}

	tp := tableprinter.New(out, isTTY, opts.IO.TerminalWidth())
	tp.AddHeader([]string{"", "NAME", "DESCRIPTION", "ELAPSED", "URL"})
	for _, c := range checks {
		if isTTY {
			mark, color := markFor(cs, c.bucket())
			tp.AddField(mark, tableprinter.WithColor(color))
			tp.AddField(c.Name)
			tp.AddField(c.Description)
			tp.AddField(opts.elapsed(c))
			tp.AddField(c.URL)
		} else {
			tp.AddField(c.Name)
			tp.AddField(c.bucket())
			tp.AddField(opts.elapsed(c))
			tp.AddField(c.URL)
			tp.AddField(c.Description)
		}
		tp.EndRow()
	}
	return tp.Render()
}

func markFor(cs *iostreams.ColorScheme, bucket string) (string, func(string) string) {
	switch bucket {
	case "pass":
		return "✓", cs.Green
	case "fail":
		return "X", cs.Red
	case "pending":
		return "*", cs.Yellow
	}
	return "-", cs.Muted
}
