package gist

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/cli/go-gh/v2/pkg/markdown"
	"github.com/cli/go-gh/v2/pkg/tableprinter"
	"github.com/cli/go-gh/v2/pkg/text"
	"github.com/spf13/cobra"
)

func newCmdList(f *cmdutil.Factory) *cobra.Command {
	var limit int
	var public, secret bool
	var filter, workspace string
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List snippets in a workspace",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if limit < 1 {
				return cmdutil.FlagErrorf("invalid limit: %d", limit)
			}
			if err := cmdutil.MutuallyExclusive("specify only one of `--public` or `--secret`", public, secret); err != nil {
				return err
			}
			var re *regexp.Regexp
			if filter != "" {
				var err error
				if re, err = regexp.Compile(filter); err != nil {
					return cmdutil.FlagErrorf("invalid --filter expression: %v", err)
				}
			}
			ws, err := defaultWorkspace(f, workspace)
			if err != nil {
				return err
			}
			c, err := client(f, ws)
			if err != nil {
				return err
			}
			// Fetch extra when filtering locally, so the limit applies to matches.
			fetch := limit
			if public || secret || re != nil {
				fetch = max(limit, 100)
			}
			all, err := c.ListSnippets(cmd.Context(), ws, fetch)
			if err != nil {
				return err
			}
			var shown []bitbucket.Snippet
			for _, s := range all {
				if (public && s.IsPrivate) || (secret && !s.IsPrivate) {
					continue
				}
				if re != nil && !re.MatchString(s.Title) && !anyMatch(re, s.FileNames()) {
					continue
				}
				shown = append(shown, s)
				if len(shown) == limit {
					break
				}
			}
			if len(shown) == 0 {
				return cmdutil.NewNoResultsError("no gists found")
			}
			ios := f.IOStreams
			isTTY := ios.IsStdoutTTY()
			cs := ios.ColorScheme()
			now := time.Now()
			tp := tableprinter.New(ios.Out, isTTY, ios.TerminalWidth())
			tp.AddHeader([]string{"ID", "DESCRIPTION", "FILES", "VISIBILITY", "UPDATED"})
			for i := range shown {
				s := &shown[i]
				files := fmt.Sprintf("%d files", len(s.Files))
				if len(s.Files) == 1 {
					files = "1 file"
				}
				tp.AddField(s.ID)
				tp.AddField(s.Title, tableprinter.WithColor(cs.Bold))
				tp.AddField(files)
				vis := visibility(s)
				if vis == "secret" {
					tp.AddField(vis, tableprinter.WithColor(cs.Red))
				} else {
					tp.AddField(vis, tableprinter.WithColor(cs.Green))
				}
				if isTTY {
					tp.AddField(text.RelativeTimeAgo(now, s.UpdatedOn), tableprinter.WithColor(cs.Muted))
				} else {
					tp.AddField(s.UpdatedOn.UTC().Format(time.RFC3339))
				}
				tp.EndRow()
			}
			return tp.Render()
		},
	}
	fl := cmd.Flags()
	fl.IntVarP(&limit, "limit", "L", 10, "Maximum number of snippets to fetch")
	fl.BoolVar(&public, "public", false, "Show only public snippets")
	fl.BoolVar(&secret, "secret", false, "Show only secret (private) snippets")
	fl.StringVar(&filter, "filter", "", "Filter snippets by title or file name using a regular `expression`")
	fl.StringVarP(&workspace, "workspace", "w", "", "Workspace to list snippets from (default: your default workspace)")
	return cmd
}

func anyMatch(re *regexp.Regexp, values []string) bool {
	for _, v := range values {
		if re.MatchString(v) {
			return true
		}
	}
	return false
}

func newCmdView(f *cmdutil.Factory) *cobra.Command {
	var filename string
	var raw, listFiles, web bool
	cmd := &cobra.Command{
		Use:   "view [<id> | <url>]",
		Short: "View a snippet",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			var r ref
			var err error
			switch {
			case len(args) > 0:
				r, err = parseRef(f, args[0])
			case f.IOStreams.CanPrompt():
				r, err = selectSnippet(ctx, f)
			default:
				return cmdutil.FlagErrorf("snippet ID or URL required when not running interactively")
			}
			if err != nil {
				return err
			}
			c, err := client(f, r.Workspace)
			if err != nil {
				return err
			}
			s, err := c.GetSnippet(ctx, r.Workspace, r.ID)
			if err != nil {
				return err
			}
			ios := f.IOStreams
			if web {
				if ios.IsStderrTTY() {
					fmt.Fprintf(ios.ErrOut, "Opening %s in your browser.\n", strings.TrimPrefix(s.Links.HTML.Href, "https://"))
				}
				return f.Browser.Browse(s.Links.HTML.Href)
			}
			names := s.FileNames()
			if listFiles {
				for _, n := range names {
					fmt.Fprintln(ios.Out, n)
				}
				return nil
			}
			if filename != "" {
				if _, ok := s.Files[filename]; !ok {
					return fmt.Errorf("gist has no file %q; files: %s", filename, strings.Join(names, ", "))
				}
				names = []string{filename}
			}
			isTTY := ios.IsStdoutTTY()
			cs := ios.ColorScheme()
			if isTTY && filename == "" && s.Title != "" {
				fmt.Fprintf(ios.Out, "%s\n\n", cs.Bold(s.Title))
			}
			headers := filename == "" && (isTTY || len(names) > 1)
			for i, name := range names {
				content, err := c.SnippetFileContent(ctx, r.Workspace, r.ID, name)
				if err != nil {
					return err
				}
				body := string(content)
				if isTTY && !raw && isMarkdown(name) {
					if rendered, err := markdown.Render(body, markdown.WithTheme(ios.TerminalTheme()), markdown.WithWrap(ios.TerminalWidth())); err == nil {
						body = rendered
					}
				}
				if i > 0 {
					fmt.Fprintln(ios.Out)
				}
				if headers {
					fmt.Fprintf(ios.Out, "%s\n\n", cs.Muted(name))
				}
				fmt.Fprint(ios.Out, body)
				if !strings.HasSuffix(body, "\n") {
					fmt.Fprintln(ios.Out)
				}
			}
			return nil
		},
	}
	fl := cmd.Flags()
	fl.StringVarP(&filename, "filename", "f", "", "Display a single file from the snippet")
	fl.BoolVar(&listFiles, "files", false, "List file names from the snippet")
	fl.BoolVarP(&raw, "raw", "r", false, "Print raw instead of rendered snippet contents")
	fl.BoolVarP(&web, "web", "w", false, "Open snippet in the browser")
	return cmd
}

func isMarkdown(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".md", ".markdown":
		return true
	}
	return false
}
