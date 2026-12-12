// Package view is `bb pr view`.
package view

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/internal/git"
	"github.com/adegoodyer/bb/pkg/cmd/pr/shared"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/iostreams"
	"github.com/cli/go-gh/v2/pkg/markdown"
	"github.com/cli/go-gh/v2/pkg/text"
	"github.com/spf13/cobra"
)

type Options struct {
	IO         *iostreams.IOStreams
	HttpClient func() (*http.Client, error)
	BaseRepo   func() (bbrepo.Repo, error)
	GitClient  *git.Client
	Browser    cmdutil.Browser
	Now        func() time.Time

	Selector string
	Comments bool
	Web      bool
	Exporter *cmdutil.Exporter
}

func NewCmdView(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{IO: f.IOStreams, HttpClient: f.HttpClient, BaseRepo: f.BaseRepo, GitClient: f.GitClient, Browser: f.Browser, Now: time.Now}
	cmd := &cobra.Command{
		Use:   "view [<number> | <url> | <branch>]",
		Short: "View a pull request",
		Long: heredoc.Doc(`
			Display the title, body, and other information about a pull request.

			Without an argument, the pull request that belongs to the current branch
			is displayed.

			With ` + "`--web`" + ` flag, open the pull request in a web browser instead.
		`),
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				opts.Selector = args[0]
			}
			if runF != nil {
				return runF(opts)
			}
			return viewRun(cmd.Context(), opts)
		},
	}
	cmd.Flags().BoolVarP(&opts.Web, "web", "w", false, "Open a pull request in the browser")
	cmd.Flags().BoolVarP(&opts.Comments, "comments", "c", false, "View pull request comments")
	cmdutil.AddJSONFlags(cmd, &opts.Exporter, bitbucket.PullRequestFields)
	return cmd
}

func viewRun(ctx context.Context, opts *Options) error {
	httpClient, err := opts.HttpClient()
	if err != nil {
		return err
	}
	client := bitbucket.NewClient(httpClient)
	pr, repo, err := shared.FindPullRequest(ctx, shared.FindOptions{
		Arg: opts.Selector, BaseRepo: opts.BaseRepo, GitClient: opts.GitClient, Client: client,
	})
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
	if opts.Exporter != nil {
		prs := []bitbucket.PullRequest{*pr}
		if err := shared.FillForExport(ctx, client, repo, prs, opts.Exporter.Fields()); err != nil {
			return err
		}
		return opts.Exporter.Write(opts.IO, &prs[0])
	}

	isTTY := opts.IO.IsStdoutTTY()
	if opts.Comments {
		comments, err := client.Comments(ctx, repo.Workspace, repo.Name, pr.ID)
		if err != nil {
			return err
		}
		if err := opts.IO.StartPager(); err != nil {
			fmt.Fprintf(opts.IO.ErrOut, "failed to start pager: %v\n", err)
		}
		defer opts.IO.StopPager()
		if isTTY {
			printCommentsTTY(opts, comments)
		} else {
			printCommentsRaw(opts, comments)
		}
		return nil
	}

	ds, err := client.Diffstat(ctx, repo.Workspace, repo.Name, pr.ID)
	if err != nil {
		return err
	}
	if !isTTY {
		printRaw(opts, pr, ds)
		return nil
	}
	statuses, err := client.PullRequestStatuses(ctx, repo.Workspace, repo.Name, pr.ID)
	if err != nil {
		return err
	}
	if err := opts.IO.StartPager(); err != nil {
		fmt.Fprintf(opts.IO.ErrOut, "failed to start pager: %v\n", err)
	}
	defer opts.IO.StopPager()
	return printTTY(opts, repo, pr, ds, statuses)
}

// reviewerList is gh's "login (State), ..." for reviewers and deciding participants.
func reviewerList(pr *bitbucket.PullRequest) string {
	state := map[string]string{}
	var order []string
	add := func(nick, s string) {
		if _, seen := state[nick]; !seen {
			order = append(order, nick)
		}
		if s != "" || state[nick] == "" {
			state[nick] = s
		}
	}
	for _, r := range pr.Reviewers {
		add(r.Nickname, "Requested")
	}
	for _, p := range pr.Participants {
		switch {
		case p.State != nil && *p.State == "changes_requested":
			add(p.User.Nickname, "Changes requested")
		case p.Approved:
			add(p.User.Nickname, "Approved")
		}
	}
	parts := make([]string, len(order))
	for i, n := range order {
		parts[i] = fmt.Sprintf("%s (%s)", n, state[n])
	}
	return strings.Join(parts, ", ")
}

func printRaw(opts *Options, pr *bitbucket.PullRequest, ds *bitbucket.DiffstatSummary) {
	out := opts.IO.Out
	fmt.Fprintf(out, "title:\t%s\n", pr.Title)
	fmt.Fprintf(out, "state:\t%s\n", pr.GHState())
	fmt.Fprintf(out, "author:\t%s\n", pr.Author.Nickname)
	fmt.Fprintf(out, "reviewers:\t%s\n", reviewerList(pr))
	fmt.Fprintf(out, "number:\t%d\n", pr.ID)
	fmt.Fprintf(out, "url:\t%s\n", pr.Links.HTML.Href)
	fmt.Fprintf(out, "additions:\t%d\n", ds.Additions)
	fmt.Fprintf(out, "deletions:\t%d\n", ds.Deletions)
	fmt.Fprintln(out, "--")
	fmt.Fprintln(out, pr.Description)
}

func printTTY(opts *Options, repo bbrepo.Repo, pr *bitbucket.PullRequest, ds *bitbucket.DiffstatSummary, statuses []bitbucket.CommitStatus) error {
	cs := opts.IO.ColorScheme()
	out := opts.IO.Out

	fmt.Fprintf(out, "%s %s\n", cs.Bold(pr.Title), cs.Muted(fmt.Sprintf("%s#%d", repo.FullName(), pr.ID)))
	verb := "wants to merge into"
	if pr.State == "MERGED" {
		verb = "merged into"
	}
	fmt.Fprintf(out, "%s • %s %s %s from %s • %s\n",
		stateLabel(cs, pr), pr.Author.Nickname, verb, cs.Cyan(pr.Destination.Branch.Name), cs.Cyan(pr.Source.Branch.Name),
		cs.Muted(text.RelativeTimeAgo(opts.Now(), pr.CreatedOn)))

	stats := fmt.Sprintf("%s %s", cs.Green(fmt.Sprintf("+%d", ds.Additions)), cs.Red(fmt.Sprintf("-%d", ds.Deletions)))
	if checks := checksSummary(cs, statuses); checks != "" {
		stats += " • " + checks
	}
	fmt.Fprintln(out, stats)
	if reviewers := reviewerList(pr); reviewers != "" {
		fmt.Fprintf(out, "%s %s\n", cs.Bold("Reviewers:"), reviewers)
	}

	body := cs.Muted("  No description provided")
	if strings.TrimSpace(pr.Description) != "" {
		rendered, err := markdown.Render(pr.Description,
			markdown.WithTheme(opts.IO.TerminalTheme()), markdown.WithWrap(opts.IO.TerminalWidth()))
		if err != nil {
			return err
		}
		body = strings.TrimRight(rendered, "\n")
	}
	fmt.Fprintf(out, "\n%s\n\n", body)
	fmt.Fprintln(out, cs.Muted("View this pull request on Bitbucket: "+pr.Links.HTML.Href))
	return nil
}

func stateLabel(cs *iostreams.ColorScheme, pr *bitbucket.PullRequest) string {
	switch {
	case pr.Draft && pr.State == "OPEN":
		return cs.Muted("Draft")
	case pr.State == "OPEN":
		return cs.Green("Open")
	case pr.State == "MERGED":
		return cs.Magenta("Merged")
	}
	return cs.Red("Closed")
}

// checksSummary matches gh: "× 1/3 checks failing", "- Checks pending", "✓ Checks passing".
func checksSummary(cs *iostreams.ColorScheme, statuses []bitbucket.CommitStatus) string {
	if len(statuses) == 0 {
		return ""
	}
	failed, pending := 0, 0
	for _, s := range statuses {
		switch s.State {
		case "FAILED", "STOPPED":
			failed++
		case "INPROGRESS":
			pending++
		}
	}
	switch {
	case failed > 0:
		return cs.Red(fmt.Sprintf("× %d/%d checks failing", failed, len(statuses)))
	case pending > 0:
		return cs.Yellow("- Checks pending")
	}
	return cs.Green("✓ Checks passing")
}

func printCommentsRaw(opts *Options, comments []bitbucket.Comment) {
	out := opts.IO.Out
	for _, c := range comments {
		fmt.Fprintf(out, "author:\t%s\n", c.User.Nickname)
		fmt.Fprintf(out, "created:\t%s\n", c.CreatedOn.UTC().Format(time.RFC3339))
		if c.Inline != nil {
			fmt.Fprintf(out, "path:\t%s:%d\n", c.Inline.Path, c.Line())
		}
		fmt.Fprintln(out, "--")
		fmt.Fprintln(out, c.Content.Raw)
		fmt.Fprintln(out, "--")
	}
}

func printCommentsTTY(opts *Options, comments []bitbucket.Comment) {
	cs := opts.IO.ColorScheme()
	out := opts.IO.Out
	if len(comments) == 0 {
		fmt.Fprintln(out, cs.Muted("No comments"))
		return
	}
	now := opts.Now()
	for _, c := range comments {
		fmt.Fprintf(out, "%s • %s\n", cs.Bold(c.User.Nickname), cs.Muted(text.RelativeTimeAgo(now, c.CreatedOn)))
		if c.Inline != nil {
			fmt.Fprintf(out, "%s\n", cs.Cyan(fmt.Sprintf("%s:%d", c.Inline.Path, c.Line())))
		}
		rendered, err := markdown.Render(c.Content.Raw, markdown.WithTheme(opts.IO.TerminalTheme()), markdown.WithWrap(opts.IO.TerminalWidth()))
		if err != nil {
			rendered = c.Content.Raw
		}
		fmt.Fprintf(out, "%s\n\n", strings.TrimRight(rendered, "\n"))
	}
}
