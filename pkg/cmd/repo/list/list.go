// Package list is `bb repo list`.
package list

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/iostreams"
	"github.com/cli/go-gh/v2/pkg/tableprinter"
	"github.com/cli/go-gh/v2/pkg/text"
	"github.com/spf13/cobra"
)

type Options struct {
	IO         *iostreams.IOStreams
	HttpClient func(workspace string) (*http.Client, error)
	Config     func() (*config.Config, error)
	Now        func() time.Time

	Workspace  string
	Limit      int
	Visibility string
	Fork       bool
	Source     bool
	Language   string
	Project    string
	Exporter   *cmdutil.Exporter
}

func NewCmdList(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{IO: f.IOStreams, HttpClient: f.HttpClient, Config: f.Config, Now: time.Now}
	cmd := &cobra.Command{
		Use:     "list [<workspace>]",
		Aliases: []string{"ls"},
		Short:   "List repositories in a workspace",
		Long: heredoc.Doc(`
			List repositories in a Bitbucket workspace, most recently updated first.

			With no argument, the default workspace is used (set at login, or with BB_WORKSPACE).
		`),
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				opts.Workspace = args[0]
			}
			if opts.Limit < 1 {
				return cmdutil.FlagErrorf("invalid limit: %d", opts.Limit)
			}
			if err := cmdutil.MutuallyExclusive("specify only one of `--source` or `--fork`", opts.Source, opts.Fork); err != nil {
				return err
			}
			switch opts.Visibility {
			case "", "public", "private":
			case "internal":
				return cmdutil.FlagErrorf("`--visibility internal` is not supported by Bitbucket; use public or private")
			default:
				return cmdutil.FlagErrorf("invalid argument %q for \"--visibility\" flag: valid values are {public|private}", opts.Visibility)
			}
			if runF != nil {
				return runF(opts)
			}
			return listRun(cmd.Context(), opts)
		},
	}
	cmd.Flags().IntVarP(&opts.Limit, "limit", "L", 30, "Maximum number of repositories to list")
	cmd.Flags().StringVar(&opts.Visibility, "visibility", "", "Filter by repository visibility: {public|private}")
	cmd.Flags().BoolVar(&opts.Fork, "fork", false, "Show only forks")
	cmd.Flags().BoolVar(&opts.Source, "source", false, "Show only non-forks")
	cmd.Flags().StringVarP(&opts.Language, "language", "l", "", "Filter by primary coding language")
	cmd.Flags().StringVar(&opts.Project, "project", "", "Filter by Bitbucket project `key`")
	_ = cmd.RegisterFlagCompletionFunc("visibility", cmdutil.FixedCompletion("public", "private"))
	cmdutil.AddJSONFlags(cmd, &opts.Exporter, bitbucket.RepositoryFields)
	return cmd
}

func listRun(ctx context.Context, opts *Options) error {
	workspace := opts.Workspace
	if workspace == "" {
		if cfg, err := opts.Config(); err == nil {
			workspace = cfg.Get("default_workspace")
		}
	}
	if workspace == "" {
		return errors.New("no workspace given and no default workspace set; pass a workspace or set BB_WORKSPACE")
	}

	var conds []string
	switch opts.Visibility {
	case "private":
		conds = append(conds, "is_private = true")
	case "public":
		conds = append(conds, "is_private = false")
	}
	if opts.Language != "" {
		conds = append(conds, "language = "+strconv.Quote(strings.ToLower(opts.Language)))
	}
	if opts.Project != "" {
		conds = append(conds, "project.key = "+strconv.Quote(opts.Project))
	}
	listOpts := bitbucket.ListRepositoriesOptions{Query: strings.Join(conds, " AND "), Limit: opts.Limit}
	switch {
	case opts.Fork:
		listOpts.Keep = func(r *bitbucket.Repository) bool { return r.Parent != nil }
	case opts.Source:
		listOpts.Keep = func(r *bitbucket.Repository) bool { return r.Parent == nil }
	}

	httpClient, err := opts.HttpClient(workspace)
	if err != nil {
		return err
	}
	repos, total, err := bitbucket.NewClient(httpClient).ListRepositories(ctx, workspace, listOpts)
	if err != nil {
		return err
	}

	if opts.Exporter != nil {
		items := make([]cmdutil.Exportable, len(repos))
		for i := range repos {
			items[i] = &repos[i]
		}
		return opts.Exporter.Write(opts.IO, items)
	}

	isTTY := opts.IO.IsStdoutTTY()
	cs := opts.IO.ColorScheme()
	if isTTY {
		filtered := len(conds) > 0 || listOpts.Keep != nil
		fmt.Fprintf(opts.IO.Out, "\n%s\n\n", listHeader(workspace, len(repos), total, filtered, listOpts.Keep != nil))
	}
	tp := tableprinter.New(opts.IO.Out, isTTY, opts.IO.TerminalWidth())
	tp.AddHeader([]string{"NAME", "DESCRIPTION", "INFO", "UPDATED"})
	now := opts.Now()
	for i := range repos {
		r := &repos[i]
		info := "public"
		if r.IsPrivate {
			info = "private"
		}
		if r.Parent != nil {
			info += ", fork"
		}
		tp.AddField(r.NameWithOwner(), tableprinter.WithColor(cs.Bold))
		tp.AddField(strings.Join(strings.Fields(r.Description), " "))
		tp.AddField(info, tableprinter.WithColor(cs.Muted))
		if isTTY {
			tp.AddField(text.RelativeTimeAgo(now, r.UpdatedOn), tableprinter.WithColor(cs.Muted))
		} else {
			tp.AddField(r.UpdatedOn.UTC().Format(time.RFC3339))
		}
		tp.EndRow()
	}
	return tp.Render()
}

func listHeader(workspace string, shown, total int, filtered, localFilter bool) string {
	if shown == 0 {
		if filtered {
			return "No results match your search"
		}
		return "There are no repositories in @" + workspace
	}
	match := ""
	if filtered {
		match = " that match your search"
	}
	if localFilter {
		return fmt.Sprintf("Showing %s in @%s%s", repositories(shown), workspace, match)
	}
	return fmt.Sprintf("Showing %d of %s in @%s%s", shown, repositories(total), workspace, match)
}

func repositories(n int) string {
	if n == 1 {
		return "1 repository"
	}
	return fmt.Sprintf("%d repositories", n)
}
