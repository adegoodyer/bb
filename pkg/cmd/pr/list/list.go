// Package list is `bb pr list`.
package list

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/pkg/cmd/pr/shared"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/iostreams"
	"github.com/cli/go-gh/v2/pkg/tableprinter"
	"github.com/cli/go-gh/v2/pkg/text"
	"github.com/spf13/cobra"
)

type Options struct {
	IO         *iostreams.IOStreams
	HttpClient func(workspace string) (*http.Client, error)
	BaseRepo   func() (bbrepo.Repo, error)
	Browser    cmdutil.Browser
	Now        func() time.Time

	State    string
	Author   string
	Base     string
	Head     string
	Draft    bool
	Search   string
	Limit    int
	Web      bool
	Exporter *cmdutil.Exporter
}

var stateQueries = map[string]string{
	"open":   `state = "OPEN"`,
	"merged": `state = "MERGED"`,
	"closed": `(state = "DECLINED" OR state = "SUPERSEDED" OR state = "MERGED")`,
	// Bitbucket returns only open PRs unless states are given explicitly.
	"all": `(state = "OPEN" OR state = "MERGED" OR state = "DECLINED" OR state = "SUPERSEDED")`,
}

func NewCmdList(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{IO: f.IOStreams, HttpClient: f.HttpClient, BaseRepo: f.BaseRepo, Browser: f.Browser, Now: time.Now}
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List pull requests in a repository",
		Long: heredoc.Doc(`
			List pull requests in a Bitbucket repository, newest first.

			The search query (` + "`--search`" + `) matches the title and description.
		`),
		Example: heredoc.Doc(`
			# List open pull requests you authored
			$ bb pr list --author "@me"

			# List merged pull requests into main
			$ bb pr list --state merged --base main

			# Find a pull request by title or description
			$ bb pr list --search "flaky test"
		`),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if opts.Limit < 1 {
				return cmdutil.FlagErrorf("invalid limit: %d", opts.Limit)
			}
			if _, ok := stateQueries[opts.State]; !ok {
				return cmdutil.FlagErrorf("invalid argument %q for \"-s, --state\" flag: valid values are {open|closed|merged|all}", opts.State)
			}
			if runF != nil {
				return runF(opts)
			}
			return listRun(cmd.Context(), opts)
		},
	}
	fl := cmd.Flags()
	fl.StringVarP(&opts.State, "state", "s", "open", "Filter by state: {open|closed|merged|all}")
	fl.StringVarP(&opts.Author, "author", "A", "", "Filter by author: \"@me\", nickname, display name or {uuid}")
	fl.StringVarP(&opts.Base, "base", "B", "", "Filter by base (destination) branch")
	fl.StringVarP(&opts.Head, "head", "H", "", "Filter by head (source) branch")
	fl.BoolVarP(&opts.Draft, "draft", "d", false, "Filter by draft state")
	fl.StringVarP(&opts.Search, "search", "S", "", "Search title and description")
	fl.IntVarP(&opts.Limit, "limit", "L", 30, "Maximum number of items to fetch")
	fl.BoolVarP(&opts.Web, "web", "w", false, "List pull requests in the web browser")
	_ = cmd.RegisterFlagCompletionFunc("state", cmdutil.FixedCompletion("open", "closed", "merged", "all"))
	_ = cmd.RegisterFlagCompletionFunc("base", cmdutil.CompleteBranches(f))
	_ = cmd.RegisterFlagCompletionFunc("head", cmdutil.CompleteBranches(f))
	cmdutil.AddJSONFlags(cmd, &opts.Exporter, bitbucket.PullRequestFields)
	return cmd
}

func listRun(ctx context.Context, opts *Options) error {
	repo, err := opts.BaseRepo()
	if err != nil {
		return err
	}
	if opts.Web {
		u := repo.URL() + "/pull-requests/"
		if opts.State != "open" {
			u += "?state=" + strings.ToUpper(opts.State)
		}
		if opts.IO.IsStderrTTY() {
			fmt.Fprintf(opts.IO.ErrOut, "Opening %s in your browser.\n", strings.TrimPrefix(u, "https://"))
		}
		return opts.Browser.Browse(u)
	}

	httpClient, err := opts.HttpClient(repo.Workspace)
	if err != nil {
		return err
	}
	client := bitbucket.NewClient(httpClient)

	conds := []string{stateQueries[opts.State]}
	if opts.Author != "" {
		user, err := shared.ResolveUser(ctx, client, repo.Workspace, opts.Author)
		if err != nil {
			return err
		}
		conds = append(conds, "author.uuid = "+strconv.Quote(user.UUID))
	}
	if opts.Base != "" {
		conds = append(conds, "destination.branch.name = "+strconv.Quote(opts.Base))
	}
	if opts.Head != "" {
		conds = append(conds, "source.branch.name = "+strconv.Quote(opts.Head))
	}
	if opts.Draft {
		conds = append(conds, "draft = true")
	}
	if opts.Search != "" {
		q := strconv.Quote(opts.Search)
		conds = append(conds, fmt.Sprintf("(title ~ %s OR description ~ %s)", q, q))
	}
	filtered := len(conds) > 1

	prs, total, err := client.ListPullRequests(ctx, repo.Workspace, repo.Name, strings.Join(conds, " AND "), opts.Limit)
	if err != nil {
		return err
	}

	if opts.Exporter != nil {
		if err := shared.FillForExport(ctx, client, repo, prs, opts.Exporter.Fields()); err != nil {
			return err
		}
		items := make([]cmdutil.Exportable, len(prs))
		for i := range prs {
			items[i] = &prs[i]
		}
		return opts.Exporter.Write(opts.IO, items)
	}

	if len(prs) == 0 {
		if filtered {
			return cmdutil.NewNoResultsError("no pull requests match your search in " + repo.FullName())
		}
		if opts.State == "all" {
			return cmdutil.NewNoResultsError("no pull requests in " + repo.FullName())
		}
		return cmdutil.NewNoResultsError(fmt.Sprintf("no %s pull requests in %s", opts.State, repo.FullName()))
	}

	isTTY := opts.IO.IsStdoutTTY()
	cs := opts.IO.ColorScheme()
	if isTTY {
		match := ""
		if filtered {
			match = " that match your search"
		}
		state := opts.State + " "
		if opts.State == "all" {
			state = ""
		}
		fmt.Fprintf(opts.IO.Out, "\nShowing %d of %s in %s%s\n\n", len(prs), pullRequests(total, state), repo.FullName(), match)
	}
	tp := tableprinter.New(opts.IO.Out, isTTY, opts.IO.TerminalWidth())
	tp.AddHeader([]string{"ID", "TITLE", "BRANCH", "CREATED AT"})
	now := opts.Now()
	for i := range prs {
		pr := &prs[i]
		if isTTY {
			tp.AddField("#"+strconv.Itoa(pr.ID), tableprinter.WithColor(stateColor(cs, pr)))
		} else {
			tp.AddField(strconv.Itoa(pr.ID))
		}
		tp.AddField(text.RemoveDiacritics(pr.Title))
		tp.AddField(pr.Source.Branch.Name, tableprinter.WithColor(cs.Cyan))
		if !isTTY {
			tp.AddField(pr.GHState())
		}
		if isTTY {
			tp.AddField(text.RelativeTimeAgo(now, pr.CreatedOn), tableprinter.WithColor(cs.Muted))
		} else {
			tp.AddField(pr.CreatedOn.UTC().Format(time.RFC3339))
		}
		tp.EndRow()
	}
	return tp.Render()
}

func pullRequests(n int, state string) string {
	if n == 1 {
		return "1 " + state + "pull request"
	}
	return fmt.Sprintf("%d %spull requests", n, state)
}

// stateColor matches gh: green open, gray draft, magenta merged, red closed.
func stateColor(cs *iostreams.ColorScheme, pr *bitbucket.PullRequest) func(string) string {
	switch {
	case pr.Draft:
		return cs.Muted
	case pr.State == "OPEN":
		return cs.Green
	case pr.State == "MERGED":
		return cs.Magenta
	}
	return cs.Red
}
