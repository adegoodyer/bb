// Package task is `bb pr task`: a pull request's to-do list.
package task

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/pkg/cmd/pr/shared"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/cli/go-gh/v2/pkg/tableprinter"
	"github.com/cli/go-gh/v2/pkg/text"
	"github.com/spf13/cobra"
)

func NewCmdTask(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "task <command>",
		Short: "Manage a pull request's tasks",
		Long: heredoc.Doc(`
			Work with the tasks on a pull request: things to do before it's merged.

			A repository can be set to block merging while there are unresolved tasks.
		`),
		Example: heredoc.Doc(`
			$ bb pr task create 13 --body "Add a test"
			$ bb pr task list 13
			$ bb pr task resolve 13 78161391
		`),
	}
	cmd.AddCommand(newCmdList(f), newCmdCreate(f), newCmdResolve(f, true), newCmdResolve(f, false), newCmdDelete(f))
	return cmd
}

// target is a pull request and a client for its workspace.
type target struct {
	client *bitbucket.Client
	repo   bbrepo.Repo
	pr     *bitbucket.PullRequest
}

func find(ctx context.Context, f *cmdutil.Factory, selector string) (*target, error) {
	deps := shared.NewDeps(f)
	client, pr, repo, err := deps.Find(ctx, selector)
	if err != nil {
		return nil, err
	}
	return &target{client, repo, pr}, nil
}

func (t *target) ref() string { return shared.Ref(t.repo, t.pr) }

func (t *target) tasks(ctx context.Context) ([]bitbucket.Task, error) {
	return t.client.ListTasks(ctx, t.repo.Workspace, t.repo.Name, t.pr.ID)
}

// summary is a task's text on one line.
func summary(t *bitbucket.Task) string { return strings.Join(strings.Fields(t.Content.Raw), " ") }

func first(args []string) string {
	if len(args) == 0 {
		return ""
	}
	return args[0]
}

func newCmdList(f *cmdutil.Factory) *cobra.Command {
	var state string
	var exporter *cmdutil.Exporter
	cmd := &cobra.Command{
		Use:     "list [<number> | <url> | <branch>]",
		Aliases: []string{"ls"},
		Short:   "List the tasks on a pull request",
		Long: heredoc.Doc(`
			List the tasks on a pull request, oldest first.

			Without an argument, the pull request that belongs to the current branch is selected.
		`),
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: shared.CompletePRs(f),
		RunE: func(cmd *cobra.Command, args []string) error {
			if state != "all" && state != "unresolved" && state != "resolved" {
				return cmdutil.FlagErrorf("invalid argument %q for \"-s, --state\" flag: valid values are {unresolved|resolved|all}", state)
			}
			t, err := find(cmd.Context(), f, first(args))
			if err != nil {
				return err
			}
			all, err := t.tasks(cmd.Context())
			if err != nil {
				return err
			}
			tasks := make([]bitbucket.Task, 0, len(all))
			for _, task := range all {
				if state == "all" || task.Resolved() == (state == "resolved") {
					tasks = append(tasks, task)
				}
			}
			if exporter != nil {
				items := make([]cmdutil.Exportable, len(tasks))
				for i := range tasks {
					items[i] = tasks[i]
				}
				return exporter.Write(f.IOStreams, items)
			}
			if len(tasks) == 0 {
				kind := ""
				if state != "all" {
					kind = state + " "
				}
				return cmdutil.NewNoResultsError(fmt.Sprintf("no %stasks on pull request %s", kind, t.ref()))
			}
			ios := f.IOStreams
			cs := ios.ColorScheme()
			isTTY := ios.IsStdoutTTY()
			if isTTY {
				done := 0
				for i := range all {
					if all[i].Resolved() {
						done++
					}
				}
				fmt.Fprintf(ios.Out, "\n%d of %s resolved on pull request %s\n\n", done, text.Pluralize(len(all), "task"), t.ref())
			}
			tp := tableprinter.New(ios.Out, isTTY, ios.TerminalWidth())
			tp.AddHeader([]string{"ID", "TASK", "STATE", "CREATOR"})
			for i := range tasks {
				task := &tasks[i]
				tp.AddField(strconv.Itoa(task.ID), tableprinter.WithTruncate(nil))
				tp.AddField(summary(task))
				if task.Resolved() {
					tp.AddField("resolved", tableprinter.WithColor(cs.Green))
				} else {
					tp.AddField("unresolved", tableprinter.WithColor(cs.Yellow))
				}
				tp.AddField(task.Creator.Nickname)
				tp.EndRow()
			}
			return tp.Render()
		},
	}
	cmd.Flags().StringVarP(&state, "state", "s", "all", "Filter by state: {unresolved|resolved|all}")
	_ = cmd.RegisterFlagCompletionFunc("state", cmdutil.FixedCompletion("unresolved", "resolved", "all"))
	cmdutil.AddJSONFlags(cmd, &exporter, bitbucket.TaskFields)
	return cmd
}

func newCmdCreate(f *cmdutil.Factory) *cobra.Command {
	var body, bodyFile string
	cmd := &cobra.Command{
		Use:   "create [<number> | <url> | <branch>]",
		Short: "Add a task to a pull request",
		Long: heredoc.Doc(`
			Add a task to a pull request.

			Without an argument, the pull request that belongs to the current branch is selected.
			In a terminal, you are asked for the task if it isn't given.
		`),
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: shared.CompletePRs(f),
		RunE: func(cmd *cobra.Command, args []string) error {
			provided := cmd.Flags().Changed("body") || bodyFile != ""
			if !provided && !f.IOStreams.CanPrompt() {
				return cmdutil.FlagErrorf("`--body` or `--body-file` required when not running interactively")
			}
			if err := cmdutil.MutuallyExclusive("specify only one of `--body` or `--body-file`", cmd.Flags().Changed("body"), bodyFile != ""); err != nil {
				return err
			}
			if bodyFile != "" {
				b, err := cmdutil.ReadFile(bodyFile, f.IOStreams.In)
				if err != nil {
					return err
				}
				body = b
			}
			t, err := find(cmd.Context(), f, first(args))
			if err != nil {
				return err
			}
			if !provided {
				if body, err = f.Prompter.Input("Task", ""); err != nil {
					return err
				}
			}
			if body = strings.TrimSpace(body); body == "" {
				return errors.New("task cannot be blank")
			}
			task, err := t.client.CreateTask(cmd.Context(), t.repo.Workspace, t.repo.Name, t.pr.ID, body)
			if err != nil {
				return err
			}
			if ios := f.IOStreams; ios.IsStderrTTY() {
				fmt.Fprintf(ios.ErrOut, "%s Added task %d to pull request %s\n", ios.ColorScheme().SuccessIcon(), task.ID, t.ref())
			}
			fmt.Fprintln(f.IOStreams.Out, task.Links.HTML.Href)
			return nil
		},
	}
	cmd.Flags().StringVarP(&body, "body", "b", "", "What there is to do, as `text`")
	cmd.Flags().StringVarP(&bodyFile, "body-file", "F", "", "Read body text from `file` (use \"-\" to read from standard input)")
	return cmd
}

const (
	taskArgs = " [<number> | <url> | <branch>] [<task-id>]"
	argsHelp = "Task IDs are shown by `bb pr task list`. Given only a task ID, the pull request that\n" +
		"belongs to the current branch is used. Without a task ID, you are asked to pick a task."
	// Someone giving a pull request's number alone is taken to mean a task.
	onlyNumber = "%w\nfor another pull request, give its number before the task ID"
)

func newCmdResolve(f *cmdutil.Factory, resolve bool) *cobra.Command {
	verb, short, done := "resolve", "Mark a pull request's task as done", "Resolved"
	if !resolve {
		verb, short, done = "reopen", "Mark a pull request's task as not done", "Reopened"
	}
	return &cobra.Command{
		Use:   verb + taskArgs,
		Short: short,
		Long:  short + ".\n\n" + argsHelp,
		Args:  cobra.MaximumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			t, task, err := choose(cmd.Context(), f, args, func(task *bitbucket.Task) bool { return task.Resolved() != resolve })
			if err != nil {
				return err
			}
			if err := t.client.SetTaskResolved(cmd.Context(), t.repo.Workspace, t.repo.Name, t.pr.ID, task.ID, resolve); err != nil {
				return err
			}
			if ios := f.IOStreams; ios.IsStderrTTY() {
				fmt.Fprintf(ios.ErrOut, "%s %s task %d: %s\n", ios.ColorScheme().SuccessIcon(), done, task.ID, text.Truncate(60, summary(task)))
			}
			return nil
		},
	}
}

func newCmdDelete(f *cmdutil.Factory) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete" + taskArgs,
		Short: "Delete a task from a pull request",
		Long:  "Delete a task from a pull request.\n\n" + argsHelp,
		Args:  cobra.MaximumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			ios := f.IOStreams
			if !yes && !ios.CanPrompt() {
				return cmdutil.FlagErrorf("--yes required when not running interactively")
			}
			t, task, err := choose(cmd.Context(), f, args, func(*bitbucket.Task) bool { return true })
			if err != nil {
				return err
			}
			if !yes {
				ok, err := f.Prompter.Confirm(fmt.Sprintf("Delete the task: %q?", text.Truncate(40, summary(task))), false)
				if err != nil {
					return err
				}
				if !ok {
					return cmdutil.ErrCancel
				}
			}
			if err := t.client.DeleteTask(cmd.Context(), t.repo.Workspace, t.repo.Name, t.pr.ID, task.ID); err != nil {
				return err
			}
			if ios.IsStderrTTY() {
				fmt.Fprintf(ios.ErrOut, "%s Deleted task %d from pull request %s\n", ios.ColorScheme().SuccessIcon(), task.ID, t.ref())
			}
			return nil
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Skip the confirmation prompt")
	return cmd
}

// choose reads `[<pull request>] [<task-id>]`. Without a task ID it asks for one
// of the tasks that offer allows.
func choose(ctx context.Context, f *cmdutil.Factory, args []string, offer func(*bitbucket.Task) bool) (*target, *bitbucket.Task, error) {
	selector, taskID := "", 0
	hint := "%w"
	if len(args) > 0 {
		id, err := strconv.Atoi(args[len(args)-1])
		switch {
		case err == nil && id > 0:
			taskID = id
			args = args[:len(args)-1]
			if len(args) == 0 {
				hint = onlyNumber
			}
		case len(args) == 2:
			return nil, nil, cmdutil.FlagErrorf("invalid task ID: %q", args[1])
		}
		selector = first(args) // a URL or branch alone is the pull request
	}
	if taskID == 0 && !f.IOStreams.CanPrompt() {
		return nil, nil, cmdutil.FlagErrorf("task ID required when not running interactively")
	}
	t, err := find(ctx, f, selector)
	if err != nil {
		return nil, nil, fmt.Errorf(hint, err)
	}
	all, err := t.tasks(ctx)
	if err != nil {
		return nil, nil, err
	}
	if taskID != 0 {
		for i := range all {
			if all[i].ID == taskID {
				return t, &all[i], nil
			}
		}
		return nil, nil, fmt.Errorf(hint, fmt.Errorf("no task with ID %d on pull request %s", taskID, t.ref()))
	}
	var tasks []*bitbucket.Task
	var options []string
	for i := range all {
		if offer(&all[i]) {
			tasks = append(tasks, &all[i])
			options = append(options, fmt.Sprintf("%s (%d)", text.Truncate(60, summary(&all[i])), all[i].ID))
		}
	}
	if len(tasks) == 0 {
		return nil, nil, fmt.Errorf("no tasks to choose from on pull request %s", t.ref())
	}
	i, err := f.Prompter.Select("Select a task", options[0], options)
	if err != nil {
		return nil, nil, err
	}
	return t, tasks[i], nil
}
