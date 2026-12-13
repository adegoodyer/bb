// Package clone is `bb repo clone`.
package clone

import (
	"context"
	"net/http"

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
	GitClient  *git.Client

	Repository   string
	Directory    string
	GitArgs      []string
	UpstreamName string
	NoUpstream   bool
}

func NewCmdClone(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{IO: f.IOStreams, HttpClient: f.HttpClient, Config: f.Config, GitClient: f.GitClient}
	cmd := &cobra.Command{
		Use:   "clone <repository> [<directory>] [-- <gitflags>...]",
		Short: "Clone a repository locally",
		Long: heredoc.Doc(`
			Clone a Bitbucket repository locally. Pass additional ` + "`git clone`" + ` flags by listing
			them after ` + "`--`" + `.

			If the ` + "`WORKSPACE/`" + ` portion of the ` + "`WORKSPACE/REPO`" + ` repository argument is omitted, it
			defaults to the default workspace.

			When a protocol scheme is not provided in the repository argument, the ` + "`git_protocol`" + ` will be
			chosen from your configuration. If the protocol scheme is provided, the repository will be
			cloned using the specified protocol.

			If the repository is a fork, its parent repository will be added as an additional
			git remote called ` + "`upstream`" + `. The remote name can be configured using ` + "`--upstream-remote-name`" + `.
			The ` + "`--upstream-remote-name`" + ` option supports an ` + "`@owner`" + ` value which will name
			the remote after the workspace of the parent repository.

			If the repository is a fork, its parent repository will be set as the default remote repository.
			To skip this behavior, use ` + "`--no-upstream`" + `.
		`),
		Example: heredoc.Doc(`
			# Clone a repository from a specific workspace
			$ bb repo clone acme/widgets

			# Clone a repository from your default workspace
			$ bb repo clone widgets

			# Clone a repository with additional git clone flags
			$ bb repo clone acme/widgets -- --depth=1
		`),
		Args: func(cmd *cobra.Command, args []string) error {
			n := len(args)
			if dash := cmd.ArgsLenAtDash(); dash >= 0 {
				n = dash
			}
			if n < 1 {
				return cmdutil.FlagErrorf("cannot clone: repository argument required")
			}
			if n > 2 {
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
			opts.Repository = positional[0]
			if len(positional) > 1 {
				opts.Directory = positional[1]
			}
			if runF != nil {
				return runF(opts)
			}
			return cloneRun(cmd.Context(), opts)
		},
	}
	cmd.Flags().StringVarP(&opts.UpstreamName, "upstream-remote-name", "u", "upstream", "Upstream remote name when cloning a fork")
	cmd.Flags().BoolVar(&opts.NoUpstream, "no-upstream", false, "Do not add an upstream remote when cloning a fork")
	return cmd
}

func cloneRun(ctx context.Context, opts *Options) error {
	cfg, err := opts.Config()
	if err != nil {
		return err
	}
	ref, err := bbrepo.FromFullName(opts.Repository, cfg.Get("default_workspace"))
	if err != nil {
		return err
	}
	protocol := cfg.Get("git_protocol")
	cloneURL := ref.CloneURL(protocol)
	if bbrepo.IsURL(opts.Repository) {
		cloneURL = opts.Repository
		if u, err := bbrepo.ParseURL(opts.Repository); err == nil && u.Scheme == "ssh" {
			protocol = "ssh"
		} else {
			protocol = "https"
		}
	}

	httpClient, err := opts.HttpClient(ref.Workspace)
	if err != nil {
		return err
	}
	repo, err := bitbucket.NewClient(httpClient).GetRepository(ctx, ref.Workspace, ref.Name)
	if err != nil {
		return err
	}

	dir, err := opts.GitClient.Clone(ctx, cloneURL, opts.Directory, opts.GitArgs)
	if err != nil {
		return err
	}
	if repo.Parent == nil || opts.NoUpstream {
		return nil
	}

	parent, err := bbrepo.FromFullName(repo.Parent.FullName, "")
	if err != nil {
		return err
	}
	name := opts.UpstreamName
	if name == "@owner" {
		name = parent.Workspace
	}
	if err := opts.GitClient.AddRemote(ctx, dir, name, parent.CloneURL(protocol)); err != nil {
		return err
	}
	return (&git.Client{Dir: dir}).SetRemoteResolution(ctx, name, "base")
}
