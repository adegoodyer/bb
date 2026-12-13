// Package browse is `bb browse`.
package browse

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"path"
	"regexp"
	"strconv"
	"strings"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/internal/git"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/iostreams"
	"github.com/spf13/cobra"
)

var (
	shaRE  = regexp.MustCompile(`^[0-9a-f]{7,40}$`)
	lineRE = regexp.MustCompile(`^(.*):(\d+)(?:-(\d+))?$`)
)

type Options struct {
	IO         *iostreams.IOStreams
	HttpClient func(workspace string) (*http.Client, error)
	BaseRepo   func() (bbrepo.Repo, error)
	GitClient  *git.Client
	Browser    cmdutil.Browser

	Selector  string
	Branch    string
	Commit    string
	Blame     bool
	NoBrowser bool
	Settings  bool
	Wiki      bool
	Pipelines bool
	Downloads bool
	Project   bool
}

func NewCmdBrowse(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{IO: f.IOStreams, HttpClient: f.HttpClient, BaseRepo: f.BaseRepo, GitClient: f.GitClient, Browser: f.Browser}
	cmd := &cobra.Command{
		Use:     "browse [<number> | <path> | <commit-sha>]",
		Short:   "Open repositories, pull requests, and more in the browser",
		GroupID: "core",
		Long: heredoc.Doc(`
			Transition from the terminal to the web browser to view and interact with:

			- Pull requests
			- Repository content
			- Repository home page
			- Repository settings, Pipelines and Downloads

			A path can end in ":<line>" or ":<start>-<end>" to highlight lines. Paths are
			relative to the current directory inside a clone.
		`),
		Example: heredoc.Doc(`
			# Open the home page of the current repository
			$ bb browse

			# Open pull request 217
			$ bb browse 217

			# Open main.go at line 312
			$ bb browse main.go:312

			# Open the repository's Pipelines
			$ bb browse --actions

			# Print the URL instead of opening it
			$ bb browse 217 --no-browser
		`),
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				opts.Selector = args[0]
			}
			if opts.Wiki {
				return errors.New("Bitbucket Cloud removed wikis on 20 August 2026") //nolint:staticcheck // proper noun
			}
			sections := 0
			for _, b := range []bool{opts.Settings, opts.Pipelines, opts.Downloads, opts.Project} {
				if b {
					sections++
				}
			}
			if sections > 1 || (sections == 1 && opts.Selector != "") {
				return cmdutil.FlagErrorf("arguments and the --settings, --actions, --releases and --projects flags can't be combined")
			}
			if opts.Commit != "" && opts.Branch != "" {
				return cmdutil.FlagErrorf("specify only one of `--branch` or `--commit`")
			}
			if runF != nil {
				return runF(opts)
			}
			return browseRun(cmd.Context(), opts)
		},
	}
	cmdutil.EnableRepoOverride(cmd, f)
	fl := cmd.Flags()
	fl.StringVarP(&opts.Branch, "branch", "b", "", "Select another branch by passing in the branch name")
	fl.StringVarP(&opts.Commit, "commit", "c", "", "Select another commit by passing in the commit SHA, default is the last commit")
	fl.Lookup("commit").NoOptDefVal = "last"
	fl.BoolVar(&opts.Blame, "blame", false, "Open blame view for a file")
	fl.BoolVarP(&opts.NoBrowser, "no-browser", "n", false, "Print destination URL instead of opening the browser")
	fl.BoolVarP(&opts.Settings, "settings", "s", false, "Open repository settings")
	fl.BoolVarP(&opts.Wiki, "wiki", "w", false, "Open repository wiki")
	_ = fl.MarkHidden("wiki") // kept only to explain that Bitbucket removed wikis
	fl.BoolVarP(&opts.Pipelines, "actions", "a", false, "Open repository Pipelines")
	fl.BoolVarP(&opts.Downloads, "releases", "r", false, "Open repository Downloads")
	fl.BoolVarP(&opts.Project, "projects", "p", false, "Open the repository's project")
	_ = cmd.RegisterFlagCompletionFunc("branch", cmdutil.CompleteBranches(f))
	return cmd
}

func browseRun(ctx context.Context, opts *Options) error {
	repo, err := opts.BaseRepo()
	if err != nil {
		return err
	}
	u, err := buildURL(ctx, opts, repo)
	if err != nil {
		return err
	}
	if opts.NoBrowser {
		fmt.Fprintln(opts.IO.Out, u)
		return nil
	}
	if opts.IO.IsStderrTTY() {
		fmt.Fprintf(opts.IO.ErrOut, "Opening %s in your browser.\n", strings.TrimPrefix(u, "https://"))
	}
	return opts.Browser.Browse(u)
}

func buildURL(ctx context.Context, opts *Options, repo bbrepo.Repo) (string, error) {
	base := repo.URL()
	switch {
	case opts.Settings:
		return base + "/admin", nil
	case opts.Pipelines:
		return base + "/pipelines", nil
	case opts.Downloads:
		return base + "/downloads", nil
	case opts.Project:
		r, err := fetchRepo(ctx, opts, repo)
		if err != nil {
			return "", err
		}
		if r.Project == nil {
			return "", fmt.Errorf("%s is not in a project", repo.FullName())
		}
		return fmt.Sprintf("https://bitbucket.org/%s/workspace/projects/%s", repo.Workspace, r.Project.Key), nil
	}

	commit := opts.Commit
	if commit == "last" {
		head, err := opts.GitClient.Output(ctx, "rev-parse", "HEAD")
		if err != nil {
			return "", fmt.Errorf("could not determine the last commit: %w", err)
		}
		commit = head
	}

	sel := opts.Selector
	if _, err := strconv.Atoi(sel); err == nil && sel != "" {
		return base + "/pull-requests/" + sel, nil
	}
	if sel == "" {
		switch {
		case commit != "":
			return base + "/commits/" + commit, nil
		case opts.Branch != "":
			return base + "/src/" + opts.Branch, nil
		}
		return base, nil
	}
	if shaRE.MatchString(sel) && strings.ContainsAny(sel, "abcdef") && commit == "" && opts.Branch == "" {
		return base + "/commits/" + sel, nil
	}

	file, anchor := sel, ""
	if m := lineRE.FindStringSubmatch(sel); m != nil {
		file, anchor = m[1], "#lines-"+m[2]
		if m[3] != "" {
			anchor += ":" + m[3]
		}
	}
	if prefix, err := opts.GitClient.Output(ctx, "rev-parse", "--show-prefix"); err == nil {
		file = path.Join(prefix, file)
	}
	ref := commit
	if ref == "" {
		ref = opts.Branch
	}
	if ref == "" {
		r, err := fetchRepo(ctx, opts, repo)
		if err != nil {
			return "", err
		}
		ref = r.DefaultBranch()
	}
	view := "src"
	if opts.Blame {
		view = "annotate"
	}
	return fmt.Sprintf("%s/%s/%s/%s%s", base, view, ref, file, anchor), nil
}

func fetchRepo(ctx context.Context, opts *Options, repo bbrepo.Repo) (*bitbucket.Repository, error) {
	httpClient, err := opts.HttpClient(repo.Workspace)
	if err != nil {
		return nil, err
	}
	return bitbucket.NewClient(httpClient).GetRepository(ctx, repo.Workspace, repo.Name)
}
