package search

import (
	"fmt"
	"strings"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

type codeExport struct{ bitbucket.CodeSearchFile }

func (c codeExport) ExportData(fields []string) map[string]any {
	data := map[string]any{}
	for _, f := range fields {
		switch f {
		case "path":
			data[f] = c.Path
		case "repository":
			data[f] = map[string]any{"nameWithOwner": c.Repo()}
		case "sha":
			data[f] = c.Version
		case "textMatches":
			matches := []map[string]any{}
			for _, l := range c.MatchedLines() {
				matches = append(matches, map[string]any{"line": l[0], "fragment": l[1]})
			}
			data[f] = matches
		case "url":
			data[f] = c.URL
		}
	}
	return data
}

func newCmdCode(f *cmdutil.Factory) *cobra.Command {
	var workspace, repo, language, extension, filename string
	var limit int
	var exporter *cmdutil.Exporter
	cmd := &cobra.Command{
		Use:   "code <query>",
		Short: "Search within code",
		Long: heredoc.Doc(`
			Search within code in a workspace, on each repository's default branch.

			The search is lexical: it finds the words in the query, not regular expressions.
		`),
		Example: heredoc.Doc(`
			# Search the default workspace
			$ bb search code "NewClient"

			# Search Go files in one repository
			$ bb search code "retry" -R acme/widgets --language go

			# Search files with a given name
			$ bb search code "image:" --filename bitbucket-pipelines.yml
		`),
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if limit < 1 {
				return cmdutil.FlagErrorf("invalid limit: %d", limit)
			}
			ws, r, err := target(f, workspace, repo)
			if err != nil {
				return err
			}
			var filters []any
			add := func(attr, value string) {
				if value != "" {
					filters = append(filters, map[string]any{"attribute": attr, "eq": value})
				}
			}
			if r != nil {
				add("repository", r.Name)
			}
			add("language", language)
			add("extension", strings.TrimPrefix(extension, "."))
			add("path", filename)
			var tree any
			switch len(filters) {
			case 0:
			case 1:
				tree = filters[0]
			default:
				tree = map[string]any{"and": filters}
			}

			c, err := client(f, ws)
			if err != nil {
				return err
			}
			files, total, err := c.CodeSearch(cmd.Context(), ws, strings.Join(args, " "), tree, limit)
			if err != nil {
				return err
			}
			ios := f.IOStreams
			if exporter != nil {
				items := make([]cmdutil.Exportable, len(files))
				for i := range files {
					items[i] = codeExport{files[i]}
				}
				return exporter.Write(ios, items)
			}
			if len(files) == 0 {
				return cmdutil.NewNoResultsError("no code results matched your search")
			}
			cs := ios.ColorScheme()
			if !ios.IsStdoutTTY() {
				for _, file := range files {
					for _, l := range file.MatchedLines() {
						fmt.Fprintf(ios.Out, "%s:%s:%d: %s\n", file.Repo(), file.Path, l[0], strings.TrimSpace(l[1].(string)))
					}
				}
				return nil
			}
			fmt.Fprintf(ios.Out, "\nShowing %d of %d results\n\n", len(files), max(total, len(files)))
			for i, file := range files {
				if i > 0 {
					fmt.Fprintln(ios.Out)
				}
				fmt.Fprintf(ios.Out, "%s %s\n", cs.Bold(file.Repo()), cs.Cyan(file.Path))
				for _, l := range file.MatchedLines() {
					fmt.Fprintf(ios.Out, "\t%s %s\n", cs.Muted(fmt.Sprintf("%d:", l[0])), strings.TrimSpace(l[1].(string)))
				}
			}
			return nil
		},
	}
	fl := cmd.Flags()
	fl.StringVarP(&workspace, "workspace", "w", "", "Workspace to search (default: your default workspace)")
	fl.StringVarP(&repo, "repo", "R", "", "Filter on repository, in `[WORKSPACE/]REPO` format")
	fl.StringVar(&language, "language", "", "Filter results by language")
	fl.StringVar(&extension, "extension", "", "Filter on file extension")
	fl.StringVar(&filename, "filename", "", "Filter on file name or path")
	fl.IntVarP(&limit, "limit", "L", 30, "Maximum number of code results to fetch")
	cmdutil.AddJSONFlags(cmd, &exporter, []string{"path", "repository", "sha", "textMatches", "url"})
	return cmd
}
