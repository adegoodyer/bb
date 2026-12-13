// Package comment is `bb pr comment`.
package comment

import (
	"context"
	"errors"
	"fmt"
	"path"
	"strconv"
	"strings"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bbrepo"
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

	File    string
	Line    string
	OldLine string
	inline  *bitbucket.Inline
}

func NewCmdComment(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Deps: shared.NewDeps(f), Config: f.Config, Prompter: f.Prompter, Browser: f.Browser}
	var bodyFile string
	cmd := &cobra.Command{
		Use:   "comment [<number> | <url> | <branch>]",
		Short: "Add a comment to a pull request",
		Long: heredoc.Docf(`
			Add a comment to a Bitbucket pull request.

			Without the body text supplied through flags, the command opens your editor
			when running in a terminal.

			Use %[1]s--file%[1]s to comment on a file the pull request changes, and %[1]s--line%[1]s for a line of
			it, or a range such as 10:15. Lines are counted as the pull request leaves the file;
			for lines it removed, use %[1]s--old-line%[1]s, counted as the file was before.
		`, "`"),
		Example: heredoc.Doc(`
			$ bb pr comment 13 --body "Hi from Bitbucket CLI"
			$ bb pr comment 13 --file main.go --line 42 --body "Needs a test"
			$ bb pr comment 13 --file main.go --line 10:15 --body "Extract this"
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
			if err := parseInline(opts); err != nil {
				return err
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
	fl.StringVar(&opts.File, "file", "", "Comment on a `path` in the pull request's diff")
	fl.StringVar(&opts.Line, "line", "", "Comment on a line of --file, or a `start:end` range")
	fl.StringVar(&opts.OldLine, "old-line", "", "Comment on a line of --file that was removed, or a `start:end` range")
	fl.BoolVarP(&opts.Web, "web", "w", false, "Open the web browser to write the comment")
	fl.BoolVar(&opts.EditLast, "edit-last", false, "Edit the last comment of the current user")
	fl.BoolVar(&opts.DeleteLast, "delete-last", false, "Delete the last comment of the current user")
	fl.BoolVar(&opts.CreateIfNone, "create-if-none", false, "Create a new comment if no comments are found. Can be used only with --edit-last")
	fl.BoolVar(&opts.Yes, "yes", false, "Skip the delete confirmation prompt when --delete-last is provided")
	return cmd
}

// parseInline turns the --file flags into opts.inline.
func parseInline(opts *Options) error {
	if opts.File == "" {
		if opts.Line != "" || opts.OldLine != "" {
			return cmdutil.FlagErrorf("`--line` and `--old-line` can only be used with `--file`")
		}
		return nil
	}
	if opts.EditLast || opts.DeleteLast || opts.Web {
		return cmdutil.FlagErrorf("`--file` cannot be combined with `--edit-last`, `--delete-last` or `--web`")
	}
	if err := cmdutil.MutuallyExclusive("specify only one of `--line` or `--old-line`", opts.Line != "", opts.OldLine != ""); err != nil {
		return err
	}
	opts.inline = &bitbucket.Inline{Path: path.Clean(opts.File)}
	var err error
	if opts.Line != "" {
		opts.inline.StartTo, opts.inline.To, err = parseLines("--line", opts.Line)
	} else if opts.OldLine != "" {
		opts.inline.StartFrom, opts.inline.From, err = parseLines("--old-line", opts.OldLine)
	}
	return err
}

// parseLines reads "42" or "10:15"; start is nil for one line.
func parseLines(flag, value string) (start, end *int, err error) {
	first, last, isRange := strings.Cut(value, ":")
	a, errA := strconv.Atoi(first)
	b, errB := a, errA
	if isRange {
		b, errB = strconv.Atoi(last)
	}
	if errA != nil || errB != nil || a < 1 || b < a {
		return nil, nil, cmdutil.FlagErrorf("invalid argument %q for \"%s\" flag: use a line number, or a range such as 10:15", value, flag)
	}
	if a != b {
		start = &a
	}
	return start, &b, nil
}

// checkInline reports a file or line that isn't in the diff: Bitbucket would
// accept the comment, but have nowhere to show it.
func checkInline(ctx context.Context, client *bitbucket.Client, repo bbrepo.Repo, pr *bitbucket.PullRequest, in *bitbucket.Inline) error {
	before, after, changed, err := client.DiffLines(ctx, repo.Workspace, repo.Name, pr.ID, in.Path)
	if err != nil {
		return err
	}
	if !changed {
		return fmt.Errorf("%s isn't changed by pull request %s; to list the files that are, run: bb pr diff %d --name-only", in.Path, shared.Ref(repo, pr), pr.ID)
	}
	_, end, old := in.Lines()
	lines, other := after, before
	if old {
		lines, other = before, after
	}
	switch {
	case end <= lines:
		return nil
	case lines == 0 && other == 0:
		return fmt.Errorf("%s has no lines to comment on; leave out the line to comment on the file", in.Path)
	case lines == 0 && old:
		return fmt.Errorf("%s is a new file; use `--line` instead of `--old-line`", in.Path)
	case lines == 0:
		return fmt.Errorf("%s was removed; use `--old-line` instead of `--line`", in.Path)
	case old:
		return fmt.Errorf("line %d is past the end of %s, which had %s", end, in.Path, text.Pluralize(lines, "line"))
	}
	return fmt.Errorf("line %d is past the end of %s, which has %s", end, in.Path, text.Pluralize(lines, "line"))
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

	// Before opening the editor, so that nothing written is lost.
	if opts.inline != nil {
		if err := checkInline(ctx, client, repo, pr, opts.inline); err != nil {
			return err
		}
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
		cm, err = client.CreateComment(ctx, repo.Workspace, repo.Name, pr.ID, opts.Body, opts.inline)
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
