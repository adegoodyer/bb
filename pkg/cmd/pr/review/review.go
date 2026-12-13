// Package review is `bb pr review`.
package review

import (
	"context"
	"fmt"
	"strings"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/pkg/cmd/pr/shared"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

type kind int

const (
	none kind = iota
	comment
	approve
	requestChanges
	undo
)

type Options struct {
	shared.Deps
	Config   func() (*config.Config, error)
	Prompter cmdutil.Prompter

	Selector string
	Kind     kind
	Body     string
}

func NewCmdReview(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Deps: shared.NewDeps(f), Config: f.Config, Prompter: f.Prompter}
	var flagApprove, flagRequest, flagComment, flagUndo bool
	var bodyFile string
	cmd := &cobra.Command{
		Use:   "review [<number> | <url> | <branch>]",
		Short: "Add a review to a pull request",
		Long: heredoc.Doc(`
			Add a review to a pull request.

			Without an argument, the pull request that belongs to the current branch is reviewed.

			Bitbucket approvals and change requests can't carry text, so a body given with
			` + "`--approve`" + ` or ` + "`--request-changes`" + ` is posted as a comment.

			` + "`--undo`" + ` withdraws your approval or change request.
		`),
		Example: heredoc.Doc(`
			# Approve the pull request of the current branch
			$ bb pr review --approve

			# Leave a review comment for the current branch
			$ bb pr review --comment -b "interesting"

			# Request changes on a specific pull request
			$ bb pr review 123 -r -b "needs more ASCII art"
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
			n := 0
			for k, set := range map[kind]bool{approve: flagApprove, requestChanges: flagRequest, comment: flagComment, undo: flagUndo} {
				if set {
					opts.Kind = k
					n++
				}
			}
			switch {
			case n > 1:
				return cmdutil.FlagErrorf("need exactly one of --approve, --request-changes, --comment or --undo")
			case n == 0 && !opts.IO.CanPrompt():
				return cmdutil.FlagErrorf("--approve, --request-changes, or --comment required when not running interactively")
			case opts.Kind == comment && strings.TrimSpace(opts.Body) == "":
				return cmdutil.FlagErrorf("body cannot be blank for comment review")
			case opts.Kind == requestChanges && strings.TrimSpace(opts.Body) == "":
				return cmdutil.FlagErrorf("body cannot be blank for request-changes review")
			}
			if runF != nil {
				return runF(opts)
			}
			return reviewRun(cmd.Context(), opts)
		},
	}
	fl := cmd.Flags()
	fl.BoolVarP(&flagApprove, "approve", "a", false, "Approve pull request")
	fl.BoolVarP(&flagRequest, "request-changes", "r", false, "Request changes on a pull request")
	fl.BoolVarP(&flagComment, "comment", "c", false, "Comment on a pull request")
	fl.BoolVar(&flagUndo, "undo", false, "Withdraw your approval or change request")
	fl.StringVarP(&opts.Body, "body", "b", "", "Specify the body of a review")
	fl.StringVarP(&bodyFile, "body-file", "F", "", "Read body text from `file` (use \"-\" to read from standard input)")
	return cmd
}

func reviewRun(ctx context.Context, opts *Options) error {
	client, pr, repo, err := opts.Find(ctx, opts.Selector)
	if err != nil {
		return err
	}
	if opts.Kind == none {
		if err := prompt(opts); err != nil {
			return err
		}
	}
	cs := opts.IO.ColorScheme()
	ref := shared.Ref(repo, pr)
	errOut := opts.IO.ErrOut

	if opts.Kind == undo {
		me, err := client.CurrentUser(ctx)
		if err != nil {
			return err
		}
		for _, p := range pr.Participants {
			if p.User.UUID != me.UUID || p.State == nil {
				continue
			}
			switch *p.State {
			case "approved":
				if err := client.SetReview(ctx, repo.Workspace, repo.Name, pr.ID, "approve", true); err != nil {
					return err
				}
				fmt.Fprintf(errOut, "%s Removed your approval from pull request %s\n", cs.SuccessIcon(), ref)
				return nil
			case "changes_requested":
				if err := client.SetReview(ctx, repo.Workspace, repo.Name, pr.ID, "request-changes", true); err != nil {
					return err
				}
				fmt.Fprintf(errOut, "%s Removed your change request from pull request %s\n", cs.SuccessIcon(), ref)
				return nil
			}
		}
		return fmt.Errorf("you have not approved or requested changes on %s", ref)
	}

	if strings.TrimSpace(opts.Body) != "" {
		if _, err := client.CreateComment(ctx, repo.Workspace, repo.Name, pr.ID, opts.Body, nil); err != nil {
			return err
		}
	}
	switch opts.Kind {
	case approve:
		if err := client.SetReview(ctx, repo.Workspace, repo.Name, pr.ID, "approve", false); err != nil {
			return err
		}
		fmt.Fprintf(errOut, "%s Approved pull request %s\n", cs.SuccessIcon(), ref)
	case requestChanges:
		if err := client.SetReview(ctx, repo.Workspace, repo.Name, pr.ID, "request-changes", false); err != nil {
			return err
		}
		fmt.Fprintf(errOut, "%s Requested changes to pull request %s\n", cs.Red("+"), ref)
	case comment:
		fmt.Fprintf(errOut, "%s Reviewed pull request %s\n", cs.Muted("-"), ref)
	}
	return nil
}

func prompt(opts *Options) error {
	kinds := []kind{comment, approve, requestChanges}
	labels := []string{"Comment", "Approve", "Request changes"}
	i, err := opts.Prompter.Select("What kind of review do you want to give?", labels[0], labels)
	if err != nil {
		return err
	}
	opts.Kind = kinds[i]
	if strings.TrimSpace(opts.Body) != "" {
		return nil
	}
	choices := []string{"Open an editor", "Skip"}
	j, err := opts.Prompter.Select("Review body", choices[0], choices)
	if err != nil {
		return err
	}
	if j == 0 {
		cfg, _ := opts.Config()
		text, err := cmdutil.EditText(opts.IO, cmdutil.EditorCommand(cfg), "")
		if err != nil {
			return err
		}
		opts.Body = strings.TrimSpace(text)
	}
	if opts.Kind != approve && opts.Body == "" {
		return fmt.Errorf("body cannot be blank for %s review", strings.ToLower(labels[i]))
	}
	return nil
}
