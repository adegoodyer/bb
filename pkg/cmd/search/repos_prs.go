package search

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/pkg/cmd/pr/shared"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/cli/go-gh/v2/pkg/tableprinter"
	"github.com/cli/go-gh/v2/pkg/text"
	"github.com/spf13/cobra"
)

// textQuery matches the words in name/title and description.
func textQuery(fields [2]string, words []string) string {
	q := strconv.Quote(strings.Join(words, " "))
	return fmt.Sprintf("(%s ~ %s OR %s ~ %s)", fields[0], q, fields[1], q)
}

func newCmdRepos(f *cmdutil.Factory) *cobra.Command {
	var workspace, language, visibility, forks string
	var limit int
	var exporter *cmdutil.Exporter
	cmd := &cobra.Command{
		Use:   "repos <query>",
		Short: "Search for repositories",
		Long:  "Search repositories in a workspace whose name or description contains the query.",
		Example: heredoc.Doc(`
			$ bb search repos widget
			$ bb search repos api --language go --visibility private
		`),
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if limit < 1 {
				return cmdutil.FlagErrorf("invalid limit: %d", limit)
			}
			switch forks {
			case "false", "true", "only":
			default:
				return cmdutil.FlagErrorf("invalid argument %q for \"--include-forks\" flag: valid values are {false|true|only}", forks)
			}
			ws, _, err := target(f, workspace, "")
			if err != nil {
				return err
			}
			conds := []string{textQuery([2]string{"name", "description"}, args)}
			if language != "" {
				conds = append(conds, "language = "+strconv.Quote(strings.ToLower(language)))
			}
			switch visibility {
			case "":
			case "private", "public":
				conds = append(conds, "is_private = "+strconv.FormatBool(visibility == "private"))
			default:
				return cmdutil.FlagErrorf("invalid argument %q for \"--visibility\" flag: valid values are {public|private}", visibility)
			}
			opts := bitbucket.ListRepositoriesOptions{Query: joinQuery(conds), Limit: limit}
			switch forks {
			case "false":
				opts.Keep = func(r *bitbucket.Repository) bool { return r.Parent == nil }
			case "only":
				opts.Keep = func(r *bitbucket.Repository) bool { return r.Parent != nil }
			}
			c, err := client(f, ws)
			if err != nil {
				return err
			}
			repos, total, err := c.ListRepositories(cmd.Context(), ws, opts)
			if err != nil {
				return err
			}
			ios := f.IOStreams
			if exporter != nil {
				items := make([]cmdutil.Exportable, len(repos))
				for i := range repos {
					items[i] = &repos[i]
				}
				return exporter.Write(ios, items)
			}
			if len(repos) == 0 {
				return cmdutil.NewNoResultsError("no repositories matched your search")
			}
			isTTY := ios.IsStdoutTTY()
			cs := ios.ColorScheme()
			if isTTY {
				fmt.Fprintf(ios.Out, "\nShowing %d of %d repositories\n\n", len(repos), max(total, len(repos)))
			}
			now := time.Now()
			tp := tableprinter.New(ios.Out, isTTY, ios.TerminalWidth())
			tp.AddHeader([]string{"NAME", "DESCRIPTION", "VISIBILITY", "UPDATED"})
			for i := range repos {
				r := &repos[i]
				vis := "public"
				if r.IsPrivate {
					vis = "private"
				}
				tp.AddField(r.NameWithOwner(), tableprinter.WithColor(cs.Bold))
				tp.AddField(strings.Join(strings.Fields(r.Description), " "))
				tp.AddField(vis)
				if isTTY {
					tp.AddField(text.RelativeTimeAgo(now, r.UpdatedOn), tableprinter.WithColor(cs.Muted))
				} else {
					tp.AddField(r.UpdatedOn.UTC().Format(time.RFC3339))
				}
				tp.EndRow()
			}
			return tp.Render()
		},
	}
	fl := cmd.Flags()
	fl.StringVarP(&workspace, "workspace", "w", "", "Workspace to search (default: your default workspace)")
	fl.StringVar(&language, "language", "", "Filter based on the coding language")
	fl.StringVar(&visibility, "visibility", "", "Filter based on visibility: {public|private}")
	fl.StringVar(&forks, "include-forks", "false", "Include forks in fetched repositories: {false|true|only}")
	fl.IntVarP(&limit, "limit", "L", 30, "Maximum number of repositories to fetch")
	cmdutil.AddJSONFlags(cmd, &exporter, bitbucket.RepositoryFields)
	_ = cmd.RegisterFlagCompletionFunc("include-forks", cmdutil.FixedCompletion("false", "true", "only"))
	_ = cmd.RegisterFlagCompletionFunc("visibility", cmdutil.FixedCompletion("public", "private"))
	return cmd
}

var prStates = map[string]string{
	"open":   `state = "OPEN"`,
	"closed": `(state = "DECLINED" OR state = "SUPERSEDED" OR state = "MERGED")`,
	"merged": `state = "MERGED"`,
	"":       `(state = "OPEN" OR state = "MERGED" OR state = "DECLINED" OR state = "SUPERSEDED")`,
}

func newCmdPRs(f *cmdutil.Factory) *cobra.Command {
	var workspace, repo, author, state, base, head string
	var merged, draft bool
	var limit int
	var exporter *cmdutil.Exporter
	cmd := &cobra.Command{
		Use:   "prs <query>",
		Short: "Search for pull requests",
		Long: heredoc.Doc(`
			Search pull requests whose title or description contains the query.

			With ` + "`--repo`" + `, every pull request in that repository is searched. Otherwise, the pull
			requests of one author (` + "`--author`" + `, default "@me") across the workspace are searched;
			Bitbucket has no workspace-wide pull request search beyond that.
		`),
		Example: heredoc.Doc(`
			$ bb search prs "flaky test"
			$ bb search prs timeout -R acme/widgets --state open
			$ bb search prs migration --author "Mona Lisa" --merged
		`),
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if limit < 1 {
				return cmdutil.FlagErrorf("invalid limit: %d", limit)
			}
			if merged {
				state = "merged"
			}
			stateQ, ok := prStates[state]
			if !ok {
				return cmdutil.FlagErrorf("invalid argument %q for \"--state\" flag: valid values are {open|closed|merged}", state)
			}
			ws, r, err := target(f, workspace, repo)
			if err != nil {
				return err
			}
			conds := []string{textQuery([2]string{"title", "description"}, args), stateQ}
			if draft {
				conds = append(conds, "draft = true")
			}
			if base != "" {
				conds = append(conds, "destination.branch.name = "+strconv.Quote(base))
			}
			if head != "" {
				conds = append(conds, "source.branch.name = "+strconv.Quote(head))
			}
			c, err := client(f, ws)
			if err != nil {
				return err
			}
			var prs []bitbucket.PullRequest
			var total int
			if r != nil {
				if author != "" {
					u, err := shared.ResolveUser(cmd.Context(), c, ws, author)
					if err != nil {
						return err
					}
					conds = append(conds, "author.uuid = "+strconv.Quote(u.UUID))
				}
				prs, total, err = c.ListPullRequests(cmd.Context(), r.Workspace, r.Name, joinQuery(conds), limit)
			} else {
				u, uerr := shared.ResolveUser(cmd.Context(), c, ws, firstNonEmpty(author, "@me"))
				if uerr != nil {
					return uerr
				}
				prs, total, err = c.SearchUserPullRequests(cmd.Context(), ws, u.UUID, joinQuery(conds), limit, false)
			}
			if err != nil {
				return err
			}
			ios := f.IOStreams
			if exporter != nil {
				items := make([]cmdutil.Exportable, len(prs))
				for i := range prs {
					items[i] = searchPR{&prs[i]}
				}
				return exporter.Write(ios, items)
			}
			if len(prs) == 0 {
				return cmdutil.NewNoResultsError("no pull requests matched your search")
			}
			isTTY := ios.IsStdoutTTY()
			cs := ios.ColorScheme()
			if isTTY {
				fmt.Fprintf(ios.Out, "\nShowing %d of %d pull requests\n\n", len(prs), max(total, len(prs)))
			}
			now := time.Now()
			tp := tableprinter.New(ios.Out, isTTY, ios.TerminalWidth())
			tp.AddHeader([]string{"REPO", "ID", "TITLE", "UPDATED"})
			for i := range prs {
				p := &prs[i]
				tp.AddField(p.BaseRepoFullName(), tableprinter.WithColor(cs.Muted))
				if isTTY {
					tp.AddField("#"+strconv.Itoa(p.ID), tableprinter.WithColor(cs.Green))
				} else {
					tp.AddField(strconv.Itoa(p.ID))
					tp.AddField(strings.ToLower(p.GHState()))
				}
				tp.AddField(p.Title, tableprinter.WithColor(cs.Bold))
				if isTTY {
					tp.AddField(text.RelativeTimeAgo(now, p.UpdatedOn), tableprinter.WithColor(cs.Muted))
				} else {
					tp.AddField(p.UpdatedOn.UTC().Format(time.RFC3339))
				}
				tp.EndRow()
			}
			return tp.Render()
		},
	}
	fl := cmd.Flags()
	fl.StringVarP(&workspace, "workspace", "w", "", "Workspace to search (default: your default workspace)")
	fl.StringVarP(&repo, "repo", "R", "", "Search all pull requests in one repository, in `[WORKSPACE/]REPO` format")
	fl.StringVar(&author, "author", "", "Filter by author (default \"@me\" without --repo)")
	fl.StringVar(&state, "state", "", "Filter based on state: {open|closed|merged}")
	fl.BoolVar(&merged, "merged", false, "Filter based on merged state")
	fl.BoolVar(&draft, "draft", false, "Filter based on draft state")
	fl.StringVarP(&base, "base", "B", "", "Filter on base branch name")
	fl.StringVarP(&head, "head", "H", "", "Filter on head branch name")
	fl.IntVarP(&limit, "limit", "L", 30, "Maximum number of pull requests to fetch")
	cmdutil.AddJSONFlags(cmd, &exporter, append([]string{"repository"}, bitbucket.PullRequestFields...))
	_ = cmd.RegisterFlagCompletionFunc("state", cmdutil.FixedCompletion("open", "closed", "merged"))
	return cmd
}

// searchPR adds gh's "repository" field to the PR export.
type searchPR struct{ *bitbucket.PullRequest }

func (p searchPR) ExportData(fields []string) map[string]any {
	data := p.PullRequest.ExportData(fields)
	for _, f := range fields {
		if f == "repository" {
			full := p.BaseRepoFullName()
			_, name, _ := strings.Cut(full, "/")
			data[f] = map[string]any{"name": name, "nameWithOwner": full}
		}
	}
	return data
}
