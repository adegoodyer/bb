// Package fork is `bb repo fork`.
package fork

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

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
	HttpClient func(workspace string) (*http.Client, error)
	Config     func() (*config.Config, error)
	BaseRepo   func() (bbrepo.Repo, error)
	GitClient  *git.Client
	Prompter   cmdutil.Prompter

	Repository string
	GitArgs    []string
	Workspace  string
	ForkName   string
	Clone      bool
	CloneSet   bool
	Remote     bool
	RemoteSet  bool
	RemoteName string
}

func NewCmdFork(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{IO: f.IOStreams, HttpClient: f.HttpClient, Config: f.Config, BaseRepo: f.BaseRepo, GitClient: f.GitClient, Prompter: f.Prompter}
	cmd := &cobra.Command{
		Use:   "fork [<repository>] [-- <gitflags>...]",
		Short: "Create a fork of a repository",
		Long: heredoc.Doc(`
			Create a fork of a repository.

			With no argument, creates a fork of the current repository. Otherwise, forks
			the specified repository.

			By default, the new fork is created in your default workspace; use ` + "`--workspace`" + `
			to choose another.

			Inside a clone, ` + "`--remote`" + ` renames the existing ` + "`origin`" + ` remote to ` + "`upstream`" + ` and
			adds the fork as ` + "`origin`" + `. Use ` + "`--remote-name`" + ` to add it under another name instead.
		`),
		Args: func(cmd *cobra.Command, args []string) error {
			n := len(args)
			if dash := cmd.ArgsLenAtDash(); dash >= 0 {
				n = dash
			}
			if n > 1 {
				return cmdutil.FlagErrorf("too many arguments; pass git flags after `--`")
			}
			return nil
		},
		ValidArgsFunction: cmdutil.CompleteRepoArg(f),
		RunE: func(cmd *cobra.Command, args []string) error {
			positional := args
			if dash := cmd.ArgsLenAtDash(); dash >= 0 {
				positional, opts.GitArgs = args[:dash], args[dash:]
			}
			if len(positional) > 0 {
				opts.Repository = positional[0]
			}
			if opts.Repository == "" && len(opts.GitArgs) > 0 {
				return cmdutil.FlagErrorf("repository argument required when passing git clone flags")
			}
			opts.CloneSet = cmd.Flags().Changed("clone")
			opts.RemoteSet = cmd.Flags().Changed("remote")
			if org, _ := cmd.Flags().GetString("org"); org != "" {
				opts.Workspace = org
			}
			if runF != nil {
				return runF(opts)
			}
			return forkRun(cmd.Context(), opts)
		},
	}
	fl := cmd.Flags()
	fl.StringVar(&opts.Workspace, "workspace", "", "Create the fork in a workspace")
	fl.String("org", "", "Alias of --workspace")
	fl.StringVar(&opts.ForkName, "fork-name", "", "Rename the forked repository")
	fl.BoolVar(&opts.Clone, "clone", false, "Clone the fork")
	fl.BoolVar(&opts.Remote, "remote", false, "Add a git remote for the fork")
	fl.StringVar(&opts.RemoteName, "remote-name", "origin", "Specify the name for the new remote")
	return cmd
}

func forkRun(ctx context.Context, opts *Options) error {
	cfg, err := opts.Config()
	if err != nil {
		return err
	}
	inClone := opts.Repository == ""
	var source bbrepo.Repo
	if inClone {
		if source, err = opts.BaseRepo(); err != nil {
			return err
		}
	} else if source, err = bbrepo.FromFullName(opts.Repository, cfg.Get("default_workspace")); err != nil {
		return err
	}

	workspace := opts.Workspace
	if workspace == "" {
		workspace = cfg.Get("default_workspace")
	}
	if workspace == "" {
		return fmt.Errorf("no workspace for the fork; use --workspace or set a default workspace")
	}
	body := map[string]any{"workspace": map[string]any{"slug": workspace}}
	if opts.ForkName != "" {
		body["name"] = opts.ForkName
	}
	httpClient, err := opts.HttpClient(workspace)
	if err != nil {
		return err
	}
	client := bitbucket.NewClient(httpClient)
	fork, err := client.ForkRepository(ctx, source.Workspace, source.Name, body)
	if err != nil {
		return err
	}
	forkRepo := bbrepo.New(fork.Workspace.Slug, fork.Slug)

	cs := opts.IO.ColorScheme()
	errOut := opts.IO.ErrOut
	if opts.IO.IsStderrTTY() {
		fmt.Fprintf(errOut, "%s Created fork %s\n", cs.SuccessIcon(), forkRepo.FullName())
	} else {
		fmt.Fprintln(opts.IO.Out, fork.Links.HTML.Href)
	}

	protocol := cfg.Get("git_protocol")
	g := opts.GitClient
	if inClone {
		if !opts.RemoteSet && opts.IO.CanPrompt() {
			if opts.Remote, err = opts.Prompter.Confirm("Would you like to add a remote for the fork?", true); err != nil {
				return err
			}
		}
		if !opts.Remote {
			return nil
		}
		if opts.RemoteName == "origin" && g.GetConfig(ctx, "remote.origin.url") != "" {
			if _, err := g.Output(ctx, "remote", "rename", "origin", "upstream"); err != nil {
				return err
			}
			if err := g.SetRemoteResolution(ctx, "upstream", "base"); err != nil {
				return err
			}
			if opts.IO.IsStderrTTY() {
				fmt.Fprintf(errOut, "%s Renamed remote origin to upstream\n", cs.SuccessIcon())
			}
		}
		if _, err := g.Output(ctx, "remote", "add", opts.RemoteName, forkRepo.CloneURL(protocol)); err != nil {
			return err
		}
		if opts.IO.IsStderrTTY() {
			fmt.Fprintf(errOut, "%s Added remote %s\n", cs.SuccessIcon(), opts.RemoteName)
		}
		return nil
	}

	if !opts.CloneSet && opts.IO.CanPrompt() {
		if opts.Clone, err = opts.Prompter.Confirm("Would you like to clone the fork?", true); err != nil {
			return err
		}
	}
	if !opts.Clone {
		return nil
	}
	if err := waitForFork(ctx, client, forkRepo); err != nil {
		return err
	}
	dir, err := g.Clone(ctx, forkRepo.CloneURL(protocol), "", opts.GitArgs)
	if err != nil {
		return err
	}
	if err := g.AddRemote(ctx, dir, "upstream", source.CloneURL(protocol)); err != nil {
		return err
	}
	if err := (&git.Client{Dir: dir}).SetRemoteResolution(ctx, "upstream", "base"); err != nil {
		return err
	}
	if opts.IO.IsStderrTTY() {
		fmt.Fprintf(errOut, "%s Cloned fork\n", cs.SuccessIcon())
	}
	return nil
}

// ReadyDelay is the wait between checks that a new fork is ready; tests set it to 0.
var ReadyDelay = 2 * time.Second

const readyAttempts = 15

// waitForFork waits for Bitbucket to finish creating a fork in the background,
// which it reports as "Repository currently not available".
func waitForFork(ctx context.Context, client *bitbucket.Client, repo bbrepo.Repo) error {
	for i := 0; i < readyAttempts; i++ {
		_, err := client.GetRepository(ctx, repo.Workspace, repo.Name)
		var httpErr *bitbucket.HTTPError
		if err == nil {
			return nil
		}
		if !errors.As(err, &httpErr) || !strings.Contains(httpErr.Message, "currently not available") {
			return err
		}
		if i < readyAttempts-1 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(ReadyDelay):
			}
		}
	}
	return fmt.Errorf("fork %s was created but isn't ready to clone yet; try: bb repo clone %s", repo.FullName(), repo.FullName())
}
