// Package downloads is `bb downloads`: files in a repository's Downloads.
package downloads

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"time"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/cli/go-gh/v2/pkg/tableprinter"
	"github.com/cli/go-gh/v2/pkg/text"
	"github.com/spf13/cobra"
)

func NewCmdDownloads(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "downloads <command>",
		Aliases: []string{"download"},
		Short:   "Manage files in a repository's Downloads",
		Long: heredoc.Doc(`
			Manage the files in a repository's Downloads, such as release builds.

			Downloads are a flat list of files: Bitbucket has no releases, tags or notes for them.
			Listing and getting files needs read:repository:bitbucket; uploading and deleting
			need write:repository:bitbucket.
		`),
		Example: heredoc.Doc(`
			$ bb downloads upload dist/*.tar.gz
			$ bb downloads list
			$ bb downloads get -p "*linux*"
		`),
	}
	cmdutil.EnableRepoOverride(cmd, f)
	cmd.AddCommand(newCmdList(f), newCmdUpload(f), newCmdGet(f), newCmdDelete(f))
	return cmd
}

func client(f *cmdutil.Factory) (*bitbucket.Client, bbrepo.Repo, error) {
	repo, err := f.BaseRepo()
	if err != nil {
		return nil, bbrepo.Repo{}, err
	}
	httpClient, err := f.HttpClient(repo.Workspace)
	if err != nil {
		return nil, bbrepo.Repo{}, err
	}
	return bitbucket.NewClient(httpClient), repo, nil
}

var jsonFields = []string{"createdAt", "downloads", "name", "size", "uploadedBy", "url"}

type downloadExport struct{ bitbucket.Download }

func (d downloadExport) ExportData(fields []string) map[string]any {
	data := map[string]any{}
	for _, f := range fields {
		switch f {
		case "createdAt":
			data[f] = d.CreatedOn.UTC().Format(time.RFC3339)
		case "downloads":
			data[f] = d.Downloads
		case "name":
			data[f] = d.Name
		case "size":
			data[f] = d.Size
		case "uploadedBy":
			data[f] = d.User.Nickname
		case "url":
			data[f] = d.Links.Self.Href
		}
	}
	return data
}

func newCmdList(f *cmdutil.Factory) *cobra.Command {
	var limit int
	var exporter *cmdutil.Exporter
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List files in a repository's Downloads",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if limit < 1 {
				return cmdutil.FlagErrorf("invalid limit: %d", limit)
			}
			c, repo, err := client(f)
			if err != nil {
				return err
			}
			all, err := c.ListDownloads(cmd.Context(), repo.Workspace, repo.Name)
			if err != nil {
				return err
			}
			if len(all) > limit {
				all = all[:limit]
			}
			ios := f.IOStreams
			if exporter != nil {
				out := make([]cmdutil.Exportable, len(all))
				for i := range all {
					out[i] = downloadExport{all[i]}
				}
				return exporter.Write(ios, out)
			}
			if len(all) == 0 {
				return cmdutil.NewNoResultsError("no downloads found in " + repo.FullName())
			}
			isTTY := ios.IsStdoutTTY()
			cs := ios.ColorScheme()
			now := time.Now()
			tp := tableprinter.New(ios.Out, isTTY, ios.TerminalWidth())
			tp.AddHeader([]string{"NAME", "SIZE", "DOWNLOADS", "UPLOADED BY", "CREATED"})
			for _, d := range all {
				tp.AddField(d.Name, tableprinter.WithColor(cs.Bold))
				if isTTY {
					tp.AddField(cmdutil.HumanSize(d.Size))
				} else {
					tp.AddField(strconv.FormatInt(d.Size, 10))
				}
				tp.AddField(strconv.Itoa(d.Downloads))
				tp.AddField(d.User.Nickname)
				if isTTY {
					tp.AddField(text.RelativeTimeAgo(now, d.CreatedOn), tableprinter.WithColor(cs.Muted))
				} else {
					tp.AddField(d.CreatedOn.UTC().Format(time.RFC3339))
				}
				tp.EndRow()
			}
			return tp.Render()
		},
	}
	cmd.Flags().IntVarP(&limit, "limit", "L", 30, "Maximum number of files to list")
	cmdutil.AddJSONFlags(cmd, &exporter, jsonFields)
	return cmd
}

func newCmdUpload(f *cmdutil.Factory) *cobra.Command {
	var clobber bool
	cmd := &cobra.Command{
		Use:   "upload <files>...",
		Short: "Upload files to a repository's Downloads",
		Long: heredoc.Doc(`
			Upload files to a repository's Downloads.

			Bitbucket replaces a file with the same name, so bb refuses unless --clobber is given.
		`),
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, repo, err := client(f)
			if err != nil {
				return err
			}
			if !clobber {
				existing, err := c.ListDownloads(cmd.Context(), repo.Workspace, repo.Name)
				if err != nil {
					return err
				}
				for _, p := range args {
					for _, d := range existing {
						if d.Name == filepath.Base(p) {
							return fmt.Errorf("a download named %s already exists in %s; use --clobber to replace it", d.Name, repo.FullName())
						}
					}
				}
			}
			if err := c.UploadDownloads(cmd.Context(), repo.Workspace, repo.Name, args); err != nil {
				return err
			}
			if ios := f.IOStreams; ios.IsStdoutTTY() {
				noun := "files"
				if len(args) == 1 {
					noun = "file"
				}
				fmt.Fprintf(ios.Out, "%s Uploaded %d %s to %s\n", ios.ColorScheme().SuccessIcon(), len(args), noun, repo.FullName())
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&clobber, "clobber", false, "Replace existing files of the same name")
	return cmd
}

func newCmdGet(f *cmdutil.Factory) *cobra.Command {
	var (
		patterns            []string
		dir, output         string
		clobber, skipExists bool
	)
	cmd := &cobra.Command{
		Use:   "get [<name>...]",
		Short: "Download files from a repository's Downloads",
		Long: heredoc.Doc(`
			Download files from a repository's Downloads.

			Name files, or match them with --pattern. With neither, in a terminal,
			you choose from a list.
		`),
		Example: heredoc.Doc(`
			$ bb downloads get app.zip
			$ bb downloads get -p "*.tar.gz" -D dist
			$ bb downloads get notes.txt -O -
		`),
		RunE: func(cmd *cobra.Command, args []string) error {
			if clobber && skipExists {
				return cmdutil.FlagErrorf("specify only one of --clobber or --skip-existing")
			}
			ios := f.IOStreams
			if len(args) == 0 && len(patterns) == 0 && !ios.CanPrompt() {
				return cmdutil.FlagErrorf("specify download names or --pattern when not running interactively")
			}
			ctx := cmd.Context()
			c, repo, err := client(f)
			if err != nil {
				return err
			}
			all, err := c.ListDownloads(ctx, repo.Workspace, repo.Name)
			if err != nil {
				return err
			}

			var names []string
			switch {
			case len(args) > 0:
				for _, a := range args {
					if !hasName(all, a) {
						return fmt.Errorf("no download named %s in %s", a, repo.FullName())
					}
					names = append(names, a)
				}
			case len(patterns) > 0:
				for _, d := range all {
					for _, p := range patterns {
						if ok, _ := path.Match(p, d.Name); ok {
							names = append(names, d.Name)
							break
						}
					}
				}
				if len(names) == 0 {
					return errors.New("no downloads match the given patterns")
				}
			default:
				if len(all) == 0 {
					return cmdutil.NewNoResultsError("no downloads found in " + repo.FullName())
				}
				options := make([]string, len(all))
				for i, d := range all {
					options[i] = d.Name
				}
				picked, err := f.Prompter.MultiSelect("Select downloads", nil, options)
				if err != nil {
					return err
				}
				for _, i := range picked {
					names = append(names, options[i])
				}
			}
			if output != "" && len(names) > 1 {
				return fmt.Errorf("can't write more than one download with --output; got %d", len(names))
			}

			for _, name := range names {
				dest := filepath.Join(dir, name)
				if output != "" {
					dest = output
				}
				if dest != "-" && !clobber {
					if _, err := os.Stat(dest); err == nil {
						if skipExists {
							continue
						}
						return fmt.Errorf("%s already exists (use --clobber to overwrite or --skip-existing to skip)", dest)
					}
				}
				if err := fetch(ctx, c, repo, name, dest, ios.Out); err != nil {
					return err
				}
			}
			return nil
		},
	}
	fl := cmd.Flags()
	fl.StringArrayVarP(&patterns, "pattern", "p", nil, "Download only files that match a glob pattern")
	fl.StringVarP(&dir, "dir", "D", ".", "The `directory` to download files into")
	fl.StringVarP(&output, "output", "O", "", "The `file` to write a single download to (use \"-\" to write to standard output)")
	fl.BoolVar(&clobber, "clobber", false, "Overwrite existing files of the same name")
	fl.BoolVar(&skipExists, "skip-existing", false, "Skip downloading when files of the same name exist")
	return cmd
}

func hasName(all []bitbucket.Download, name string) bool {
	for _, d := range all {
		if d.Name == name {
			return true
		}
	}
	return false
}

// fetch writes a download to dest, or to stdout when dest is "-". A file is
// written under a temporary name first, so a failed download leaves nothing behind.
func fetch(ctx context.Context, c *bitbucket.Client, repo bbrepo.Repo, name, dest string, stdout io.Writer) error {
	body, err := c.OpenDownload(ctx, repo.Workspace, repo.Name, name)
	if err != nil {
		return err
	}
	defer func() { _ = body.Close() }()
	if dest == "-" {
		_, err := io.Copy(stdout, body)
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(dest), "."+filepath.Base(dest)+".*")
	if err != nil {
		return err
	}
	if _, err := io.Copy(tmp, body); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), dest)
}

func newCmdDelete(f *cmdutil.Factory) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete <name>...",
		Short: "Delete files from a repository's Downloads",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ios := f.IOStreams
			if !yes && !ios.CanPrompt() {
				return cmdutil.FlagErrorf("--yes required when not running interactively")
			}
			c, repo, err := client(f)
			if err != nil {
				return err
			}
			if !yes {
				question := fmt.Sprintf("Delete %s from %s?", args[0], repo.FullName())
				if len(args) > 1 {
					question = fmt.Sprintf("Delete %d downloads from %s?", len(args), repo.FullName())
				}
				ok, err := f.Prompter.Confirm(question, false)
				if err != nil {
					return err
				}
				if !ok {
					return cmdutil.ErrCancel
				}
			}
			for _, name := range args {
				if err := c.DeleteDownload(cmd.Context(), repo.Workspace, repo.Name, name); err != nil {
					return err
				}
				if ios.IsStdoutTTY() {
					fmt.Fprintf(ios.Out, "%s Deleted %s from %s\n", ios.ColorScheme().SuccessIcon(), name, repo.FullName())
				}
			}
			return nil
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Skip the confirmation prompt")
	return cmd
}
