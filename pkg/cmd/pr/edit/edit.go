// Package edit is `bb pr edit`.
package edit

import (
	"context"
	"fmt"
	"strings"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/pkg/cmd/pr/shared"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

type Options struct {
	shared.Deps
	Config   func() (*config.Config, error)
	Prompter cmdutil.Prompter

	Selector       string
	Title          *string
	Body           *string
	Base           *string
	AddReviewers   []string
	RemoveReviewer []string
}

func NewCmdEdit(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Deps: shared.NewDeps(f), Config: f.Config, Prompter: f.Prompter}
	var title, body, bodyFile, base string
	cmd := &cobra.Command{
		Use:   "edit [<number> | <url> | <branch>]",
		Short: "Edit a pull request",
		Long: heredoc.Doc(`
			Edit a pull request.

			Without an argument, the pull request that belongs to the current branch
			is selected. Reviewers can be given by nickname, display name or {uuid}.
		`),
		Example: heredoc.Doc(`
			$ bb pr edit 23 --title "I found a bug" --body "Nothing works"
			$ bb pr edit 23 --add-reviewer monalisa --remove-reviewer "Octo Cat"
			$ bb pr edit 23 --base develop
		`),
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: shared.CompletePRs(f),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				opts.Selector = args[0]
			}
			fl := cmd.Flags()
			if fl.Changed("title") {
				opts.Title = &title
			}
			if fl.Changed("body") {
				opts.Body = &body
			}
			if bodyFile != "" {
				b, err := cmdutil.ReadFile(bodyFile, opts.IO.In)
				if err != nil {
					return err
				}
				opts.Body = &b
			}
			if fl.Changed("base") {
				opts.Base = &base
			}
			noFields := opts.Title == nil && opts.Body == nil && opts.Base == nil && len(opts.AddReviewers) == 0 && len(opts.RemoveReviewer) == 0
			if noFields && !opts.IO.CanPrompt() {
				return cmdutil.FlagErrorf("field to edit flag required when not running interactively")
			}
			if runF != nil {
				return runF(opts)
			}
			return editRun(cmd.Context(), opts, noFields)
		},
	}
	fl := cmd.Flags()
	fl.StringVarP(&title, "title", "t", "", "Set the new title.")
	fl.StringVarP(&body, "body", "b", "", "Set the new body.")
	fl.StringVarP(&bodyFile, "body-file", "F", "", "Read body text from `file` (use \"-\" to read from standard input)")
	fl.StringVarP(&base, "base", "B", "", "Change the base `branch` for this pull request")
	fl.StringSliceVar(&opts.AddReviewers, "add-reviewer", nil, "Add reviewers by nickname, display name or {uuid}")
	fl.StringSliceVar(&opts.RemoveReviewer, "remove-reviewer", nil, "Remove reviewers by nickname, display name or {uuid}")
	_ = cmd.RegisterFlagCompletionFunc("base", cmdutil.CompleteBranches(f))
	return cmd
}

func editRun(ctx context.Context, opts *Options, interactive bool) error {
	client, pr, repo, err := opts.Find(ctx, opts.Selector)
	if err != nil {
		return err
	}
	if interactive {
		if err := prompt(opts, pr); err != nil {
			return err
		}
	}

	title := pr.Title
	if opts.Title != nil {
		title = *opts.Title
	}
	// Bitbucket's PUT expects a title; send it with whatever else changed.
	body := map[string]any{"title": title}
	if opts.Body != nil {
		body["description"] = *opts.Body
	}
	if opts.Base != nil {
		body["destination"] = map[string]any{"branch": map[string]any{"name": *opts.Base}}
	}
	if len(opts.AddReviewers) > 0 || len(opts.RemoveReviewer) > 0 {
		reviewers, err := editReviewers(ctx, client, repo.Workspace, shared.Ref(repo, pr), pr.Reviewers, opts.AddReviewers, opts.RemoveReviewer)
		if err != nil {
			return err
		}
		list := make([]map[string]any, len(reviewers))
		for i, r := range reviewers {
			list[i] = map[string]any{"uuid": r.UUID}
		}
		body["reviewers"] = list
	}

	updated, err := client.UpdatePullRequest(ctx, repo.Workspace, repo.Name, pr.ID, body)
	if err != nil {
		return err
	}
	fmt.Fprintln(opts.IO.Out, updated.Links.HTML.Href)
	return nil
}

func matches(a bitbucket.Account, who string) bool {
	return a.UUID == who || a.AccountID == who || strings.EqualFold(a.Nickname, who) || strings.EqualFold(a.DisplayName, who)
}

func editReviewers(ctx context.Context, client *bitbucket.Client, workspace, ref string, current []bitbucket.Account, add, remove []string) ([]bitbucket.Account, error) {
	var out []bitbucket.Account
	for _, who := range remove {
		found := false
		for _, r := range current {
			if matches(r, who) {
				found = true
			}
		}
		if !found {
			return nil, fmt.Errorf("%q is not a reviewer of %s", who, ref)
		}
	}
	for _, r := range current {
		keep := true
		for _, who := range remove {
			if matches(r, who) {
				keep = false
			}
		}
		if keep {
			out = append(out, r)
		}
	}
	for _, who := range add {
		a, err := shared.ResolveUser(ctx, client, workspace, who)
		if err != nil {
			return nil, err
		}
		dup := false
		for _, r := range out {
			dup = dup || r.UUID == a.UUID
		}
		if !dup {
			out = append(out, a)
		}
	}
	return out, nil
}

func prompt(opts *Options, pr *bitbucket.PullRequest) error {
	fields := []string{"Title", "Body", "Base branch", "Reviewers"}
	picked, err := opts.Prompter.MultiSelect("What would you like to edit?", nil, fields)
	if err != nil {
		return err
	}
	for _, i := range picked {
		switch fields[i] {
		case "Title":
			t, err := opts.Prompter.Input("Title", pr.Title)
			if err != nil {
				return err
			}
			opts.Title = &t
		case "Body":
			cfg, _ := opts.Config()
			t, err := cmdutil.EditText(opts.IO, cmdutil.EditorCommand(cfg), pr.Description)
			if err != nil {
				return err
			}
			t = strings.TrimSpace(t)
			opts.Body = &t
		case "Base branch":
			b, err := opts.Prompter.Input("Base branch", pr.Destination.Branch.Name)
			if err != nil {
				return err
			}
			opts.Base = &b
		case "Reviewers":
			current := make([]string, len(pr.Reviewers))
			for i, r := range pr.Reviewers {
				current[i] = r.Nickname
			}
			v, err := opts.Prompter.Input("Reviewers (comma-separated)", strings.Join(current, ", "))
			if err != nil {
				return err
			}
			opts.RemoveReviewer = current
			opts.AddReviewers = nil
			for _, who := range strings.Split(v, ",") {
				if who = strings.TrimSpace(who); who != "" {
					opts.AddReviewers = append(opts.AddReviewers, who)
				}
			}
		}
	}
	return nil
}
