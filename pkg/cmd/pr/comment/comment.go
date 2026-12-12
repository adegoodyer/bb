// Package comment is `bb pr comment`.
package comment

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/pkg/cmd/pr/shared"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/cli/go-gh/v2/pkg/text"
	"github.com/spf13/cobra"
)

type Options struct {
	shared.Deps
	Config   func() (*config.Config, error)
	Prompter cmdutil.Prompter
	Browser  cmdutil.Browser

	Selector     string
	Body         string
	BodyProvided bool
	Editor       bool
	Web          bool
	EditLast     bool
	DeleteLast   bool
	CreateIfNone bool
	Yes          bool
}

func NewCmdComment(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Deps: shared.NewDeps(f), Config: f.Config, Prompter: f.Prompter, Browser: f.Browser}
	var bodyFile string
	cmd := &cobra.Command{
		Use:   "comment [<number> | <url> | <branch>]",
		Short: "Add a comment to a pull request",
		Long: heredoc.Doc(`
			Add a comment to a Bitbucket pull request.

			Without the body text supplied through flags, the command opens your editor
			when running in a terminal.
		`),
		Example: heredoc.Doc(`
			$ bb pr comment 13 --body "Hi from Bitbucket CLI"
			$ bb pr comment --edit-last --body "Fixed typo"
			$ bb pr comment --delete-last --yes
		`),
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: shared.CompletePRs(f),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				opts.Selector = args[0]
			}
			if bodyFile != "" {
				b, err := cmdutil.ReadFile(bodyFile, opts.IO.In)
				if err != nil {
					return err
				}
				opts.Body = b
			}
			opts.BodyProvided = cmd.Flags().Changed("body") || bodyFile != ""
			if opts.CreateIfNone && !opts.EditLast {
				return cmdutil.FlagErrorf("`--create-if-none` can only be used with `--edit-last`")
			}
			if opts.DeleteLast {
				if opts.BodyProvided || opts.Editor || opts.Web || opts.EditLast {
					return cmdutil.FlagErrorf("`--delete-last` cannot be combined with other comment flags")
				}
				if !opts.Yes && !opts.IO.CanPrompt() {
					return cmdutil.FlagErrorf("should provide --yes to confirm deletion in non-interactive mode")
				}
			} else if !opts.BodyProvided && !opts.Editor && !opts.Web && !opts.IO.CanPrompt() {
				return cmdutil.FlagErrorf("`--body`, `--body-file`, `--editor` or `--web` required when not running interactively")
			}
			if runF != nil {
				return runF(opts)
			}
			return commentRun(cmd.Context(), opts)
		},
	}
	fl := cmd.Flags()
	fl.StringVarP(&opts.Body, "body", "b", "", "The comment body `text`")
	fl.StringVarP(&bodyFile, "body-file", "F", "", "Read body text from `file` (use \"-\" to read from standard input)")
	fl.BoolVarP(&opts.Editor, "editor", "e", false, "Skip prompts and open the text editor to write the body in")
	fl.BoolVarP(&opts.Web, "web", "w", false, "Open the web browser to write the comment")
	fl.BoolVar(&opts.EditLast, "edit-last", false, "Edit the last comment of the current user")
	fl.BoolVar(&opts.DeleteLast, "delete-last", false, "Delete the last comment of the current user")
	fl.BoolVar(&opts.CreateIfNone, "create-if-none", false, "Create a new comment if no comments are found. Can be used only with --edit-last")
	fl.BoolVar(&opts.Yes, "yes", false, "Skip the delete confirmation prompt when --delete-last is provided")
	return cmd
}

func commentRun(ctx context.Context, opts *Options) error {
	client, pr, repo, err := opts.Find(ctx, opts.Selector)
	if err != nil {
		return err
	}
	if opts.Web {
		u := pr.Links.HTML.Href
		if opts.IO.IsStderrTTY() {
			fmt.Fprintf(opts.IO.ErrOut, "Opening %s in your browser.\n", strings.TrimPrefix(u, "https://"))
		}
		return opts.Browser.Browse(u)
	}

	var last *bitbucket.Comment
	if opts.EditLast || opts.DeleteLast {
		if last, err = lastOwnComment(ctx, client, repo.Workspace, repo.Name, pr.ID); err != nil {
			return err
		}
		if last == nil && (!opts.EditLast || !opts.CreateIfNone) {
			return errors.New("no comments found for current user")
		}
	}

	if opts.DeleteLast {
		if !opts.Yes {
			ok, err := opts.Prompter.Confirm(fmt.Sprintf("Delete the comment: %q?", text.Truncate(40, last.Content.Raw)), false)
			if err != nil {
				return err
			}
			if !ok {
				return cmdutil.ErrCancel
			}
		}
		if err := client.DeleteComment(ctx, repo.Workspace, repo.Name, pr.ID, last.ID); err != nil {
			return err
		}
		fmt.Fprintln(opts.IO.ErrOut, "Comment deleted")
		return nil
	}

	if !opts.BodyProvided {
		cfg, _ := opts.Config()
		initial := ""
		if last != nil {
			initial = last.Content.Raw
		}
		t, err := cmdutil.EditText(opts.IO, cmdutil.EditorCommand(cfg), initial)
		if err != nil {
			return err
		}
		opts.Body = strings.TrimSpace(t)
	}
	if strings.TrimSpace(opts.Body) == "" {
		return errors.New("comment body cannot be blank")
	}

	var cm *bitbucket.Comment
	if last != nil {
		cm, err = client.UpdateComment(ctx, repo.Workspace, repo.Name, pr.ID, last.ID, opts.Body)
	} else {
		cm, err = client.CreateComment(ctx, repo.Workspace, repo.Name, pr.ID, opts.Body)
	}
	if err != nil {
		return err
	}
	fmt.Fprintln(opts.IO.Out, cm.Links.HTML.Href)
	return nil
}

func lastOwnComment(ctx context.Context, client *bitbucket.Client, workspace, slug string, id int) (*bitbucket.Comment, error) {
	me, err := client.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	comments, err := client.Comments(ctx, workspace, slug, id)
	if err != nil {
		return nil, err
	}
	for i := len(comments) - 1; i >= 0; i-- {
		if comments[i].User.UUID == me.UUID {
			return &comments[i], nil
		}
	}
	return nil, nil
}
