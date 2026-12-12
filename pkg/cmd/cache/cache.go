// Package cache is `bb cache`: Bitbucket Pipelines caches.
package cache

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/cli/go-gh/v2/pkg/tableprinter"
	"github.com/cli/go-gh/v2/pkg/text"
	"github.com/spf13/cobra"
)

var fields = []string{"createdAt", "id", "key", "path", "sizeInBytes"}

func NewCmdCache(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "cache <command>",
		Short:   "Manage Bitbucket Pipelines caches",
		Long:    "Work with Bitbucket Pipelines caches.",
		GroupID: "pipelines",
	}
	cmdutil.EnableRepoOverride(cmd, f)
	cmd.AddCommand(newCmdList(f), newCmdDelete(f))
	return cmd
}

type cacheExport struct{ bitbucket.PipelineCache }

func (c cacheExport) ExportData(fs []string) map[string]any {
	data := map[string]any{}
	for _, f := range fs {
		switch f {
		case "createdAt":
			data[f] = c.CreatedOn.UTC().Format(time.RFC3339)
		case "id":
			data[f] = displayID(c.UUID)
		case "key":
			data[f] = c.Name
		case "path":
			data[f] = c.Path
		case "sizeInBytes":
			data[f] = c.FileSizeBytes
		}
	}
	return data
}

// displayID drops a UUID's braces so it's easy to copy; delete accepts either form.
func displayID(uuid string) string { return strings.Trim(uuid, "{}") }

func setup(f *cmdutil.Factory) (bbrepo.Repo, *bitbucket.Client, error) {
	repo, err := f.BaseRepo()
	if err != nil {
		return repo, nil, err
	}
	httpClient, err := f.HttpClient()
	if err != nil {
		return repo, nil, err
	}
	return repo, bitbucket.NewClient(httpClient), nil
}

func newCmdList(f *cmdutil.Factory) *cobra.Command {
	var key, sortBy, order string
	var limit int
	var exporter *cmdutil.Exporter
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List Bitbucket Pipelines caches",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			switch sortBy {
			case "created_at", "size_in_bytes":
			case "last_accessed_at":
				return cmdutil.FlagErrorf("`--sort last_accessed_at` is not supported: Bitbucket doesn't record when caches were last used")
			default:
				return cmdutil.FlagErrorf("invalid argument %q for \"-S, --sort\" flag: valid values are {created_at|size_in_bytes}", sortBy)
			}
			if order != "asc" && order != "desc" {
				return cmdutil.FlagErrorf("invalid argument %q for \"-O, --order\" flag: valid values are {asc|desc}", order)
			}
			if limit < 1 {
				return cmdutil.FlagErrorf("invalid limit: %d", limit)
			}
			repo, client, err := setup(f)
			if err != nil {
				return err
			}
			all, err := client.ListCaches(cmd.Context(), repo.Workspace, repo.Name)
			if err != nil {
				return err
			}
			var caches []bitbucket.PipelineCache
			for _, c := range all {
				if strings.HasPrefix(c.Name, key) {
					caches = append(caches, c)
				}
			}
			sort.SliceStable(caches, func(i, j int) bool {
				less := caches[i].CreatedOn.Before(caches[j].CreatedOn)
				if sortBy == "size_in_bytes" {
					less = caches[i].FileSizeBytes < caches[j].FileSizeBytes
				}
				if order == "desc" {
					return !less
				}
				return less
			})
			total := len(caches)
			if len(caches) > limit {
				caches = caches[:limit]
			}
			if exporter != nil {
				items := make([]cmdutil.Exportable, len(caches))
				for i := range caches {
					items[i] = cacheExport{caches[i]}
				}
				return exporter.Write(f.IOStreams, items)
			}
			if len(caches) == 0 {
				return cmdutil.NewNoResultsError("no caches found in " + repo.FullName())
			}
			ios := f.IOStreams
			isTTY := ios.IsStdoutTTY()
			if isTTY {
				fmt.Fprintf(ios.Out, "\nShowing %d of %d caches in %s\n\n", len(caches), total, repo.FullName())
			}
			now := time.Now()
			tp := tableprinter.New(ios.Out, isTTY, ios.TerminalWidth())
			tp.AddHeader([]string{"ID", "KEY", "PATH", "SIZE", "CREATED"})
			for _, c := range caches {
				tp.AddField(displayID(c.UUID))
				tp.AddField(c.Name, tableprinter.WithColor(ios.ColorScheme().Bold))
				tp.AddField(c.Path)
				tp.AddField(humanSize(c.FileSizeBytes))
				if isTTY {
					tp.AddField(text.RelativeTimeAgo(now, c.CreatedOn), tableprinter.WithColor(ios.ColorScheme().Muted))
				} else {
					tp.AddField(c.CreatedOn.UTC().Format(time.RFC3339))
				}
				tp.EndRow()
			}
			return tp.Render()
		},
	}
	fl := cmd.Flags()
	fl.StringVarP(&key, "key", "k", "", "Filter by cache key prefix")
	fl.IntVarP(&limit, "limit", "L", 30, "Maximum number of caches to fetch")
	fl.StringVarP(&sortBy, "sort", "S", "created_at", "Sort fetched caches: {created_at|size_in_bytes}")
	fl.StringVarP(&order, "order", "O", "desc", "Order of caches returned: {asc|desc}")
	cmdutil.AddJSONFlags(cmd, &exporter, fields)
	_ = cmd.RegisterFlagCompletionFunc("sort", cmdutil.FixedCompletion("created_at", "size_in_bytes"))
	_ = cmd.RegisterFlagCompletionFunc("order", cmdutil.FixedCompletion("asc", "desc"))
	return cmd
}

func newCmdDelete(f *cmdutil.Factory) *cobra.Command {
	var all, succeedOnNone bool
	cmd := &cobra.Command{
		Use:   "delete [<cache-id> | <cache-key> | --all]",
		Short: "Delete Bitbucket Pipelines caches",
		Long: heredoc.Doc(`
			Delete Bitbucket Pipelines caches.

			Deleting by key removes every version of that cache; deleting by ID removes one.
		`),
		Example: heredoc.Doc(`
			# Delete every version of a cache by key
			$ bb cache delete go-mod

			# Delete a cache by ID
			$ bb cache delete 3c8b5f0e-2b7f-4a8e-9c2d-1a2b3c4d5e6f

			# Delete all caches
			$ bb cache delete --all
		`),
		Args: func(cmd *cobra.Command, args []string) error {
			if all == (len(args) == 1) || len(args) > 1 {
				return cmdutil.FlagErrorf("specify a cache to delete or use --all")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, client, err := setup(f)
			if err != nil {
				return err
			}
			arg := ""
			if len(args) > 0 {
				arg = args[0]
			}
			n, err := deleteCaches(cmd.Context(), client, repo, arg, all)
			if err != nil {
				return err
			}
			if n == 0 {
				if succeedOnNone {
					return nil
				}
				return fmt.Errorf("no caches to delete")
			}
			if f.IOStreams.IsStdoutTTY() {
				noun := "caches"
				if n == 1 {
					noun = "cache"
				}
				fmt.Fprintf(f.IOStreams.Out, "%s Deleted %d %s from %s\n", f.IOStreams.ColorScheme().SuccessIcon(), n, noun, repo.FullName())
			}
			return nil
		},
	}
	cmd.Flags().BoolVarP(&all, "all", "a", false, "Delete all caches")
	cmd.Flags().BoolVar(&succeedOnNone, "succeed-on-no-caches", false, "Return exit code 0 if no caches found. Must be used in conjunction with `--all`")
	return cmd
}

// deleteCaches returns how many cache versions were deleted.
func deleteCaches(ctx context.Context, client *bitbucket.Client, repo bbrepo.Repo, arg string, all bool) (int, error) {
	caches, err := client.ListCaches(ctx, repo.Workspace, repo.Name)
	if err != nil {
		return 0, err
	}
	if all {
		counts := map[string]int{}
		var names []string
		for _, c := range caches {
			if counts[c.Name] == 0 {
				names = append(names, c.Name)
			}
			counts[c.Name]++
		}
		for _, name := range names {
			if err := client.DeleteCachesByName(ctx, repo.Workspace, repo.Name, name); err != nil {
				return 0, err
			}
		}
		return len(caches), nil
	}
	id := displayID(arg)
	byName := 0
	for _, c := range caches {
		if displayID(c.UUID) == id {
			return 1, client.DeleteCache(ctx, repo.Workspace, repo.Name, c.UUID)
		}
		if c.Name == arg {
			byName++
		}
	}
	if byName == 0 {
		return 0, fmt.Errorf("could not find a cache matching %q in %s", arg, repo.FullName())
	}
	return byName, client.DeleteCachesByName(ctx, repo.Workspace, repo.Name, arg)
}

// humanSize formats bytes as gh does: B, KiB, MiB, GiB with two decimals.
func humanSize(n int64) string {
	switch {
	case n < 1024:
		return fmt.Sprintf("%d B", n)
	case n < 1024*1024:
		return fmt.Sprintf("%.2f KiB", float64(n)/1024)
	case n < 1024*1024*1024:
		return fmt.Sprintf("%.2f MiB", float64(n)/(1024*1024))
	}
	return fmt.Sprintf("%.2f GiB", float64(n)/(1024*1024*1024))
}
