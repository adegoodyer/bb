// Package status is `bb pr status`.
package status

import (
	"context"
	"fmt"
	"os"
	"strconv"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/pkg/cmd/pr/shared"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/iostreams"
	"github.com/cli/go-gh/v2/pkg/text"
	"github.com/spf13/cobra"
)

const sectionLimit = 10

type Options struct {
	shared.Deps
	Factory *cmdutil.Factory

	Conflicts bool
	Exporter  *cmdutil.Exporter
}

func NewCmdStatus(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Deps: shared.NewDeps(f), Factory: f}
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show status of relevant pull requests",
		Long: heredoc.Doc(`
			Show the pull request for the current branch, open pull requests you created,
			and open pull requests where you are a reviewer.
		`),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if runF != nil {
				return runF(opts)
			}
			return statusRun(cmd.Context(), opts)
		},
	}
	cmd.Flags().BoolVarP(&opts.Conflicts, "conflict-status", "c", false, "Display the merge conflict status of each pull request")
	cmdutil.AddJSONFlags(cmd, &opts.Exporter, bitbucket.PullRequestFields)
	return cmd
}

// entry is a PR with what its status line needs.
type entry struct {
	pr        *bitbucket.PullRequest
	statuses  []bitbucket.CommitStatus
	conflicts *bool
}

type loader struct {
	ctx       context.Context
	client    *bitbucket.Client
	repo      bbrepo.Repo
	conflicts bool
	cache     map[int]*entry
}

// load fetches the full PR (lists omit reviewers) and its statuses once per PR.
func (l *loader) load(id int) (*entry, error) {
	if e, ok := l.cache[id]; ok {
		return e, nil
	}
	pr, err := l.client.GetPullRequest(l.ctx, l.repo.Workspace, l.repo.Name, id)
	if err != nil {
		return nil, err
	}
	statuses, err := l.client.PullRequestStatuses(l.ctx, l.repo.Workspace, l.repo.Name, id)
	if err != nil {
		return nil, err
	}
	e := &entry{pr: pr, statuses: statuses}
	if l.conflicts {
		checks, err := l.client.MergeabilityChecks(l.ctx, l.repo.Workspace, l.repo.Name, id)
		if err != nil {
			return nil, err
		}
		has := false
		for _, c := range checks {
			has = has || (c.Type == "git_mergeability_check" && c.Blocking)
		}
		e.conflicts = &has
	}
	l.cache[id] = e
	return e, nil
}

func (l *loader) query(q string) ([]*entry, error) {
	prs, _, err := l.client.ListPullRequests(l.ctx, l.repo.Workspace, l.repo.Name, q, sectionLimit)
	if err != nil {
		return nil, err
	}
	out := make([]*entry, 0, len(prs))
	for _, p := range prs {
		e, err := l.load(p.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, nil
}

func statusRun(ctx context.Context, opts *Options) error {
	repo, err := opts.BaseRepo()
	if err != nil {
		return err
	}
	httpClient, err := opts.HttpClient(repo.Workspace)
	if err != nil {
		return err
	}
	client := bitbucket.NewClient(httpClient)
	me, err := client.CurrentUser(ctx)
	if err != nil {
		return err
	}
	l := &loader{ctx: ctx, client: client, repo: repo, conflicts: opts.Conflicts, cache: map[int]*entry{}}

	// As in gh, the current-branch section is skipped when the repo is given explicitly.
	branch := ""
	if opts.Factory.RepoOverride == "" && os.Getenv("BB_REPO") == "" {
		if b, err := opts.GitClient.CurrentBranch(ctx); err == nil {
			branch = b
		}
	}
	var current *entry
	if branch != "" {
		for _, q := range []string{
			fmt.Sprintf(`source.branch.name = %s AND state = "OPEN"`, strconv.Quote(branch)),
			fmt.Sprintf(`source.branch.name = %s`, strconv.Quote(branch)),
		} {
			found, err := l.query(q)
			if err != nil {
				return err
			}
			if len(found) > 0 {
				current = found[0]
				break
			}
		}
	}
	mine, err := l.query(fmt.Sprintf(`author.uuid = %s AND state = "OPEN"`, strconv.Quote(me.UUID)))
	if err != nil {
		return err
	}
	review, err := l.query(fmt.Sprintf(`reviewers.uuid = %s AND state = "OPEN"`, strconv.Quote(me.UUID)))
	if err != nil {
		return err
	}

	if opts.Exporter != nil {
		return exportJSON(ctx, opts, client, repo, current, mine, review)
	}

	cs := opts.IO.ColorScheme()
	out := opts.IO.Out
	fmt.Fprintf(out, "\n%s\n\n", cs.Bold("Relevant pull requests in "+repo.FullName()))
	if branch != "" {
		fmt.Fprintln(out, cs.Bold("Current branch"))
		if current == nil {
			fmt.Fprintf(out, "  %s\n", cs.Muted("There is no pull request associated with "+cs.Cyan("["+branch+"]")))
		} else {
			printEntry(opts.IO, current, true)
		}
		fmt.Fprintln(out)
	}
	fmt.Fprintln(out, cs.Bold("Created by you"))
	printSection(opts.IO, mine, "You have no open pull requests")
	fmt.Fprintln(out, cs.Bold("Requesting a code review from you"))
	printSection(opts.IO, review, "You have no pull requests to review")
	return nil
}

func printSection(ios *iostreams.IOStreams, entries []*entry, empty string) {
	if len(entries) == 0 {
		fmt.Fprintf(ios.Out, "  %s\n", ios.ColorScheme().Muted(empty))
	}
	for _, e := range entries {
		printEntry(ios, e, false)
	}
	fmt.Fprintln(ios.Out)
}

func printEntry(ios *iostreams.IOStreams, e *entry, showState bool) {
	cs := ios.ColorScheme()
	pr := e.pr
	title := text.Truncate(max(ios.TerminalWidth()-len(pr.Source.Branch.Name)-12, 20), pr.Title)
	fmt.Fprintf(ios.Out, "  %s  %s %s\n", cs.Green("#"+strconv.Itoa(pr.ID)), title, cs.Cyan("["+pr.Source.Branch.Name+"]"))

	var parts []string
	if showState && pr.State != "OPEN" {
		label := "Closed"
		if pr.State == "MERGED" {
			label = "Merged"
		}
		parts = append(parts, cs.Muted("- "+label))
	}
	if s := shared.ChecksSummary(cs, e.statuses); s != "" {
		parts = append(parts, s)
	}
	switch pr.ReviewDecision() {
	case "CHANGES_REQUESTED":
		parts = append(parts, cs.Red("+ Changes requested"))
	case "APPROVED":
		parts = append(parts, cs.Green("✓ Approved"))
	case "REVIEW_REQUIRED":
		parts = append(parts, cs.Yellow("- Review required"))
	}
	if e.conflicts != nil {
		if *e.conflicts {
			parts = append(parts, cs.Red("× Merge conflicts"))
		} else {
			parts = append(parts, cs.Green("✓ No merge conflicts"))
		}
	}
	if len(parts) > 0 {
		line := parts[0]
		for _, p := range parts[1:] {
			line += " - " + p
		}
		fmt.Fprintf(ios.Out, "  %s\n", line)
	}
}

func exportJSON(ctx context.Context, opts *Options, client *bitbucket.Client, repo bbrepo.Repo, current *entry, mine, review []*entry) error {
	fields := opts.Exporter.Fields()
	export := func(entries []*entry) ([]map[string]any, error) {
		out := []map[string]any{}
		for _, e := range entries {
			prs := []bitbucket.PullRequest{*e.pr}
			if err := shared.FillForExport(ctx, client, repo, prs, fields); err != nil {
				return nil, err
			}
			out = append(out, prs[0].ExportData(fields))
		}
		return out, nil
	}
	data := map[string]any{"currentBranch": nil}
	if current != nil {
		c, err := export([]*entry{current})
		if err != nil {
			return err
		}
		data["currentBranch"] = c[0]
	}
	var err error
	if data["createdBy"], err = export(mine); err != nil {
		return err
	}
	if data["needsReview"], err = export(review); err != nil {
		return err
	}
	return opts.Exporter.Write(opts.IO, data)
}
