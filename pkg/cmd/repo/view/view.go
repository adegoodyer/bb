// Package view is `bb repo view`.
package view

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/iostreams"
	"github.com/cli/go-gh/v2/pkg/markdown"
	"github.com/spf13/cobra"
)

type Options struct {
	IO         *iostreams.IOStreams
	HttpClient func(workspace string) (*http.Client, error)
	Config     func() (*config.Config, error)
	BaseRepo   func() (bbrepo.Repo, error)
	Browser    cmdutil.Browser

	RepoArg  string
	Branch   string
	Web      bool
	Exporter *cmdutil.Exporter
}

func NewCmdView(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{IO: f.IOStreams, HttpClient: f.HttpClient, Config: f.Config, BaseRepo: f.BaseRepo, Browser: f.Browser}
	cmd := &cobra.Command{
		Use:   "view [<repository>]",
		Short: "View a repository",
		Long: heredoc.Doc(`
			Display the description and the README of a Bitbucket repository.

			With no argument, the repository for the current directory is displayed.

			With ` + "`--web`" + `, open the repository in a web browser instead.

			With ` + "`--branch`" + `, view a specific branch of the repository.
		`),
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: cmdutil.CompleteRepoArg(f),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				opts.RepoArg = args[0]
			}
			if runF != nil {
				return runF(opts)
			}
			return viewRun(cmd.Context(), opts)
		},
	}
	cmd.Flags().BoolVarP(&opts.Web, "web", "w", false, "Open a repository in the browser")
	cmd.Flags().StringVarP(&opts.Branch, "branch", "b", "", "View a specific branch of the repository")
	_ = cmd.RegisterFlagCompletionFunc("branch", cmdutil.CompleteBranches(f))
	cmdutil.AddJSONFlags(cmd, &opts.Exporter, bitbucket.RepositoryFields)
	return cmd
}

func resolveRepo(opts *Options) (bbrepo.Repo, error) {
	if opts.RepoArg == "" {
		return opts.BaseRepo()
	}
	defaultWorkspace := ""
	if cfg, err := opts.Config(); err == nil {
		defaultWorkspace = cfg.Get("default_workspace")
	}
	return bbrepo.FromFullName(opts.RepoArg, defaultWorkspace)
}

func viewRun(ctx context.Context, opts *Options) error {
	ref, err := resolveRepo(opts)
	if err != nil {
		return err
	}
	if opts.Web {
		u := ref.URL()
		if opts.Branch != "" {
			u += "/src/" + opts.Branch
		}
		if opts.IO.IsStderrTTY() {
			fmt.Fprintf(opts.IO.ErrOut, "Opening %s in your browser.\n", strings.TrimPrefix(u, "https://"))
		}
		return opts.Browser.Browse(u)
	}
	httpClient, err := opts.HttpClient(ref.Workspace)
	if err != nil {
		return err
	}
	client := bitbucket.NewClient(httpClient)
	repo, err := client.GetRepository(ctx, ref.Workspace, ref.Name)
	if err != nil {
		return err
	}
	if opts.Exporter != nil {
		return opts.Exporter.Write(opts.IO, repo)
	}
	branch := opts.Branch
	if branch == "" {
		branch = repo.DefaultBranch()
	}
	readme, err := client.GetReadme(ctx, ref.Workspace, ref.Name, branch)
	if err != nil && !errors.Is(err, bitbucket.ErrNoReadme) {
		return err
	}

	out := opts.IO.Out
	if opts.IO.IsStdoutTTY() {
		return printTTY(opts, repo, readme)
	}
	fmt.Fprintf(out, "name:\t%s\n", repo.NameWithOwner())
	fmt.Fprintf(out, "description:\t%s\n", repo.Description)
	if readme != nil {
		fmt.Fprintln(out, "--")
		fmt.Fprint(out, readme.Content)
		fmt.Fprintln(out)
	}
	return nil
}

func printTTY(opts *Options, repo *bitbucket.Repository, readme *bitbucket.Readme) error {
	cs := opts.IO.ColorScheme()
	out := opts.IO.Out

	description := repo.Description
	if description == "" {
		description = cs.Muted("No description provided")
	}
	body := cs.Muted("This repository does not have a README")
	if readme != nil {
		body = readme.Content
		if isMarkdown(readme.Path) {
			rendered, err := markdown.Render(readme.Content,
				markdown.WithTheme(opts.IO.TerminalTheme()),
				markdown.WithWrap(opts.IO.TerminalWidth()),
				markdown.WithBaseURL(repo.Links.HTML.Href+"/src/"+repo.DefaultBranch()+"/"))
			if err != nil {
				return err
			}
			body = rendered
		}
	}
	fmt.Fprintln(out, cs.Bold(repo.NameWithOwner()))
	fmt.Fprintln(out, description)
	fmt.Fprintln(out)
	fmt.Fprintln(out, strings.TrimRight(body, "\n"))
	fmt.Fprintln(out)
	fmt.Fprintln(out, cs.Muted("View this repository on Bitbucket: "+repo.Links.HTML.Href))
	return nil
}

func isMarkdown(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown", ".mdown", ".mkdn":
		return true
	}
	return false
}
