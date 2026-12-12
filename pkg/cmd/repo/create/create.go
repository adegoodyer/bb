// Package create is `bb repo create`.
package create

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
	"github.com/adegoodyer/bb/internal/git"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/iostreams"
	"github.com/spf13/cobra"
)

type Options struct {
	IO         *iostreams.IOStreams
	HttpClient func() (*http.Client, error)
	Config     func() (*config.Config, error)
	GitClient  *git.Client
	Prompter   cmdutil.Prompter

	Name          string
	Description   string
	Homepage      string
	Public        bool
	Private       bool
	Internal      bool
	DisableIssues bool
	DisableWiki   bool
	Project       string
	Language      string
	ForkPolicy    string
	Clone         bool
	Source        string
	Remote        string
	Push          bool
}

func NewCmdCreate(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{IO: f.IOStreams, HttpClient: f.HttpClient, Config: f.Config, GitClient: f.GitClient, Prompter: f.Prompter}
	cmd := &cobra.Command{
		Use:     "create [<[workspace/]name>]",
		Aliases: []string{"new"},
		Short:   "Create a new repository",
		Long: heredoc.Doc(`
			Create a new Bitbucket repository.

			To create a repository interactively, use ` + "`bb repo create`" + ` with no arguments.

			To create a remote repository non-interactively, supply the repository name and one of
			` + "`--public`" + ` or ` + "`--private`" + `. Without a workspace, the default workspace is used.
			Without ` + "`--project`" + `, Bitbucket puts the repository in the workspace's default project.

			To push an existing local repository, use ` + "`--source`" + ` with the path to it, and
			` + "`--push`" + ` to push the current branch.
		`),
		Example: heredoc.Doc(`
			# Create a repository interactively
			$ bb repo create

			# Create a private repository in a project
			$ bb repo create acme/widgets --private --project WID

			# Create a repository from the current directory and push it
			$ bb repo create widgets --private --source . --push
		`),
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				opts.Name = args[0]
			}
			if opts.Internal {
				return cmdutil.FlagErrorf("`--internal` is not supported by Bitbucket; use `--private`")
			}
			if opts.Public && opts.Private {
				return cmdutil.FlagErrorf("expected exactly one of `--public` or `--private`")
			}
			if opts.Push && opts.Source == "" {
				return cmdutil.FlagErrorf("`--push` requires `--source`")
			}
			if opts.Clone && opts.Source != "" {
				return cmdutil.FlagErrorf("the `--source` option is not supported with `--clone`")
			}
			if !opts.IO.CanPrompt() {
				if opts.Name == "" {
					return cmdutil.FlagErrorf("name argument required when not running interactively")
				}
				if !opts.Public && !opts.Private {
					return cmdutil.FlagErrorf("`--public` or `--private` required when not running interactively")
				}
			}
			if runF != nil {
				return runF(opts)
			}
			return createRun(cmd.Context(), opts)
		},
	}
	fl := cmd.Flags()
	fl.StringVarP(&opts.Description, "description", "d", "", "Description of the repository")
	fl.StringVarP(&opts.Homepage, "homepage", "h", "", "Repository home page `URL`")
	fl.BoolVar(&opts.Public, "public", false, "Make the new repository public")
	fl.BoolVar(&opts.Private, "private", false, "Make the new repository private")
	fl.BoolVar(&opts.Internal, "internal", false, "Not supported by Bitbucket")
	fl.BoolVar(&opts.DisableIssues, "disable-issues", false, "Disable issues in the new repository")
	fl.BoolVar(&opts.DisableWiki, "disable-wiki", false, "Disable wiki in the new repository")
	fl.StringVar(&opts.Project, "project", "", "Bitbucket project `key` for the new repository")
	fl.StringVar(&opts.Language, "language", "", "Primary language of the repository")
	fl.StringVar(&opts.ForkPolicy, "fork-policy", "", "Fork policy: {allow_forks|no_public_forks|no_forks}")
	fl.BoolVarP(&opts.Clone, "clone", "c", false, "Clone the new repository to the current directory")
	fl.StringVarP(&opts.Source, "source", "s", "", "Specify `path` to local repository to use as source")
	fl.StringVarP(&opts.Remote, "remote", "r", "origin", "Specify remote name for the new repository")
	fl.BoolVar(&opts.Push, "push", false, "Push local commits to the new repository")
	_ = cmd.RegisterFlagCompletionFunc("fork-policy", cmdutil.FixedCompletion("allow_forks", "no_public_forks", "no_forks"))
	return cmd
}

func createRun(ctx context.Context, opts *Options) error {
	cfg, err := opts.Config()
	if err != nil {
		return err
	}
	httpClient, err := opts.HttpClient()
	if err != nil {
		return err
	}
	client := bitbucket.NewClient(httpClient)

	if opts.Name == "" || (!opts.Public && !opts.Private) {
		if err := prompt(ctx, opts, client, cfg); err != nil {
			return err
		}
	}
	ref, err := bbrepo.FromFullName(opts.Name, cfg.Get("default_workspace"))
	if err != nil {
		return err
	}

	body := map[string]any{"scm": "git", "is_private": opts.Private}
	if opts.Description != "" {
		body["description"] = opts.Description
	}
	if opts.Homepage != "" {
		body["website"] = opts.Homepage
	}
	if opts.Project != "" {
		body["project"] = map[string]any{"key": opts.Project}
	}
	if opts.DisableIssues {
		body["has_issues"] = false
	}
	if opts.DisableWiki {
		body["has_wiki"] = false
	}
	if opts.Language != "" {
		body["language"] = opts.Language
	}
	if opts.ForkPolicy != "" {
		body["fork_policy"] = opts.ForkPolicy
	}
	repo, err := client.CreateRepository(ctx, ref.Workspace, ref.Name, body)
	if err != nil {
		return err
	}

	out := opts.IO.Out
	if opts.IO.IsStdoutTTY() {
		fmt.Fprintf(out, "%s Created repository %s on Bitbucket\n  %s\n", opts.IO.ColorScheme().SuccessIcon(), repo.NameWithOwner(), repo.Links.HTML.Href)
	} else {
		fmt.Fprintln(out, repo.Links.HTML.Href)
	}

	created := bbrepo.New(repo.Workspace.Slug, repo.Slug)
	cloneURL := created.CloneURL(cfg.Get("git_protocol"))
	switch {
	case opts.Clone:
		_, err := opts.GitClient.Clone(ctx, cloneURL, "", nil)
		return err
	case opts.Source != "":
		src := &git.Client{Dir: opts.Source, Stdin: opts.GitClient.Stdin, Stdout: opts.GitClient.Stdout, Stderr: opts.GitClient.Stderr}
		if _, err := src.Output(ctx, "remote", "add", opts.Remote, cloneURL); err != nil {
			return err
		}
		if opts.IO.IsStdoutTTY() {
			fmt.Fprintf(out, "%s Added remote %s\n", opts.IO.ColorScheme().SuccessIcon(), cloneURL)
		}
		if opts.Push {
			return src.Run(ctx, "push", "--set-upstream", opts.Remote, "HEAD")
		}
	}
	return nil
}

func prompt(ctx context.Context, opts *Options, client *bitbucket.Client, cfg *config.Config) error {
	modes := []string{"Create a new repository on Bitbucket from scratch", "Push an existing local repository to Bitbucket"}
	mode, err := opts.Prompter.Select("What would you like to do?", modes[0], modes)
	if err != nil {
		return err
	}
	defaultName := ""
	if mode == 1 {
		if opts.Source == "" {
			if opts.Source, err = opts.Prompter.Input("Path to local repository", "."); err != nil {
				return err
			}
		}
		if abs, err := filepath.Abs(opts.Source); err == nil {
			defaultName = filepath.Base(abs)
		}
	}
	if opts.Name == "" {
		if opts.Name, err = opts.Prompter.Input("Repository name", defaultName); err != nil {
			return err
		}
	}
	if opts.Description == "" {
		if opts.Description, err = opts.Prompter.Input("Description", ""); err != nil {
			return err
		}
	}
	if !opts.Public && !opts.Private {
		vis := []string{"Public", "Private"}
		i, err := opts.Prompter.Select("Visibility", vis[1], vis)
		if err != nil {
			return err
		}
		opts.Private = i == 1
		opts.Public = i == 0
	}
	ref, err := bbrepo.FromFullName(opts.Name, cfg.Get("default_workspace"))
	if err != nil {
		return err
	}
	if opts.Project == "" {
		// Listing projects needs the read:project scope; without it, Bitbucket picks the default project.
		if projects, err := client.Projects(ctx, ref.Workspace); err == nil && len(projects) > 0 {
			labels := make([]string, len(projects))
			for i, p := range projects {
				labels[i] = p.Key + " - " + p.Name
			}
			i, err := opts.Prompter.Select("Project", labels[0], labels)
			if err != nil {
				return err
			}
			opts.Project = projects[i].Key
		}
	}
	if mode == 1 {
		if opts.Remote, err = opts.Prompter.Input("What should the new remote be called?", opts.Remote); err != nil {
			return err
		}
		if opts.Push, err = opts.Prompter.Confirm(fmt.Sprintf("Would you like to push commits from the current branch to %q?", opts.Remote), true); err != nil {
			return err
		}
	}
	visibility := "public"
	if opts.Private {
		visibility = "private"
	}
	ok, err := opts.Prompter.Confirm(fmt.Sprintf("This will create %q as a %s repository on Bitbucket. Continue?", ref.FullName(), visibility), true)
	if err != nil {
		return err
	}
	if !ok {
		return cmdutil.ErrCancel
	}
	opts.Name = ref.FullName()
	if strings.TrimSpace(opts.Name) == "" {
		return errors.New("repository name must not be blank")
	}
	return nil
}
