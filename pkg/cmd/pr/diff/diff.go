// Package diff is `bb pr diff`.
package diff

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/internal/git"
	"github.com/adegoodyer/bb/pkg/cmd/pr/shared"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/iostreams"
	"github.com/spf13/cobra"
)

type Options struct {
	IO         *iostreams.IOStreams
	HttpClient func() (*http.Client, error)
	BaseRepo   func() (bbrepo.Repo, error)
	GitClient  *git.Client
	Browser    cmdutil.Browser

	Selector string
	Color    string
	NameOnly bool
	Patch    bool
	Exclude  []string
	Web      bool
}

func NewCmdDiff(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{IO: f.IOStreams, HttpClient: f.HttpClient, BaseRepo: f.BaseRepo, GitClient: f.GitClient, Browser: f.Browser}
	cmd := &cobra.Command{
		Use:   "diff [<number> | <url> | <branch>]",
		Short: "View changes in a pull request",
		Long: heredoc.Doc(`
			View changes in a pull request.

			Without an argument, the pull request that belongs to the current branch
			is selected.

			With ` + "`--web`" + ` flag, open the pull request diff in a web browser instead.
		`),
		Example: heredoc.Doc(`
			# See diff for current branch
			$ bb pr diff

			# See diff for a specific PR
			$ bb pr diff 123

			# Exclude files from diff output
			$ bb pr diff --exclude '*.yml' --exclude 'generated/*'
		`),
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: shared.CompletePRs(f),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				opts.Selector = args[0]
			}
			switch opts.Color {
			case "auto", "always", "never":
			default:
				return cmdutil.FlagErrorf("the value for `--color` must be one of \"auto\", \"always\", or \"never\"")
			}
			if err := cmdutil.MutuallyExclusive("specify only one of `--name-only` or `--patch`", opts.NameOnly, opts.Patch); err != nil {
				return err
			}
			if runF != nil {
				return runF(opts)
			}
			return diffRun(cmd.Context(), opts)
		},
	}
	cmd.Flags().StringVar(&opts.Color, "color", "auto", "Use color in diff output: {always|never|auto}")
	cmd.Flags().BoolVar(&opts.NameOnly, "name-only", false, "Display only names of changed files")
	cmd.Flags().BoolVar(&opts.Patch, "patch", false, "Display diff in patch format")
	cmd.Flags().StringSliceVarP(&opts.Exclude, "exclude", "e", nil, "Exclude files matching glob `patterns` from the diff")
	cmd.Flags().BoolVarP(&opts.Web, "web", "w", false, "Open the pull request diff in the browser")
	_ = cmd.RegisterFlagCompletionFunc("color", cmdutil.FixedCompletion("always", "never", "auto"))
	return cmd
}

func diffRun(ctx context.Context, opts *Options) error {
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
		u := pr.Links.HTML.Href + "/diff"
		if opts.IO.IsStderrTTY() {
			fmt.Fprintf(opts.IO.ErrOut, "Opening %s in your browser.\n", strings.TrimPrefix(u, "https://"))
		}
		return opts.Browser.Browse(u)
	}

	if opts.NameOnly {
		ds, err := client.Diffstat(ctx, repo.Workspace, repo.Name, pr.ID)
		if err != nil {
			return err
		}
		for _, f := range ds.Files {
			if !excluded(f, opts.Exclude) {
				fmt.Fprintln(opts.IO.Out, f)
			}
		}
		return nil
	}

	kind := "diff"
	if opts.Patch {
		kind = "patch"
	}
	raw, err := client.PullRequestDiff(ctx, repo.Workspace, repo.Name, pr.ID, kind)
	if err != nil {
		return err
	}
	if len(opts.Exclude) > 0 {
		raw = filterDiff(raw, opts.Exclude)
	}

	if err := opts.IO.StartPager(); err != nil {
		fmt.Fprintf(opts.IO.ErrOut, "failed to start pager: %v\n", err)
	}
	defer opts.IO.StopPager()

	color := opts.Color == "always" || (opts.Color == "auto" && opts.IO.IsStdoutTTY() && opts.IO.ColorEnabled())
	if !color {
		_, err = opts.IO.Out.Write(raw)
		return err
	}
	return colorize(opts.IO.Out, raw)
}

const (
	bold  = "\x1b[1m"
	red   = "\x1b[0;31m"
	green = "\x1b[0;32m"
	cyan  = "\x1b[0;36m"
	reset = "\x1b[0m"
)

// colorize colours diff lines as gh does: bold headers, cyan hunks, green/red changes.
func colorize(w io.Writer, diff []byte) error {
	scanner := bufio.NewScanner(bytes.NewReader(diff))
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
	inHeader := false
	for scanner.Scan() {
		line := scanner.Text()
		color := ""
		switch {
		case strings.HasPrefix(line, "diff --git "):
			inHeader, color = true, bold
		case inHeader && strings.HasPrefix(line, "@@"):
			inHeader, color = false, cyan
		case inHeader:
			color = bold
		case strings.HasPrefix(line, "@@"):
			color = cyan
		case strings.HasPrefix(line, "+"):
			color = green
		case strings.HasPrefix(line, "-"):
			color = red
		}
		var err error
		if color == "" {
			_, err = fmt.Fprintln(w, line)
		} else {
			_, err = fmt.Fprintf(w, "%s%s%s\n", color, line, reset)
		}
		if err != nil {
			return err
		}
	}
	return scanner.Err()
}

// filterDiff drops the sections of files matching any pattern.
func filterDiff(diff []byte, patterns []string) []byte {
	var out bytes.Buffer
	keep := true
	for _, line := range strings.SplitAfter(string(diff), "\n") {
		if strings.HasPrefix(line, "diff --git ") {
			keep = !sectionExcluded(line, patterns)
		}
		if keep {
			out.WriteString(line)
		}
	}
	return out.Bytes()
}

func sectionExcluded(header string, patterns []string) bool {
	fields := strings.Fields(header)
	for _, f := range fields[2:] {
		if p, ok := strings.CutPrefix(f, "a/"); ok && excluded(p, patterns) {
			return true
		}
		if p, ok := strings.CutPrefix(f, "b/"); ok && excluded(p, patterns) {
			return true
		}
	}
	return false
}

// excluded matches the full path or its base name against each glob.
func excluded(file string, patterns []string) bool {
	for _, p := range patterns {
		if ok, _ := path.Match(p, file); ok {
			return true
		}
		if ok, _ := path.Match(p, path.Base(file)); ok {
			return true
		}
	}
	return false
}
