// Package merge is `bb pr merge`.
package merge

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/pkg/cmd/pr/shared"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

// strategies lists Bitbucket's merge strategies with gh-style labels and past tense.
var strategies = []struct{ name, label, done string }{
	{"merge_commit", "Create a merge commit", "Merged"},
	{"squash", "Squash and merge", "Squashed and merged"},
	{"fast_forward", "Fast-forward", "Merged"},
	{"squash_fast_forward", "Squash and fast-forward", "Squashed and merged"},
	{"rebase_fast_forward", "Rebase and merge", "Rebased and merged"},
	{"rebase_merge", "Rebase and create a merge commit", "Rebased and merged"},
}

func strategyInfo(name string) (label, done string) {
	for _, s := range strategies {
		if s.name == name {
			return s.label, s.done
		}
	}
	return name, "Merged"
}

type Options struct {
	shared.Deps
	Config   func() (*config.Config, error)
	Prompter cmdutil.Prompter

	Selector        string
	Strategy        string
	DeleteBranch    bool
	DeleteBranchSet bool
	Subject         string
	Body            string
	Auto            bool
	DisableAuto     bool
	MatchHeadCommit string
}

func NewCmdMerge(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Deps: shared.NewDeps(f), Config: f.Config, Prompter: f.Prompter}
	var flagMerge, flagSquash, flagRebase bool
	var bodyFile string
	cmd := &cobra.Command{
		Use:   "merge [<number> | <url> | <branch>]",
		Short: "Merge a pull request",
		Long: heredoc.Doc(`
			Merge a pull request on Bitbucket.

			Without an argument, the pull request that belongs to the current branch
			is selected.

			` + "`--merge`" + `, ` + "`--squash`" + ` and ` + "`--rebase`" + ` use Bitbucket's merge_commit, squash and
			rebase_fast_forward strategies. Use ` + "`--strategy`" + ` for fast_forward, squash_fast_forward or
			rebase_merge. Only the strategies allowed on the destination branch can be used.

			If the destination branch has a merge queue, the pull request is added to the queue.
			Remove it again with ` + "`--disable-auto`" + `.
		`),
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: shared.CompletePRs(f),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				opts.Selector = args[0]
			}
			if opts.Auto {
				return cmdutil.FlagErrorf("`--auto` is not supported: the Bitbucket API has no auto-merge; on branches with a merge queue, `bb pr merge` queues the pull request")
			}
			n := 0
			for name, set := range map[string]bool{"merge_commit": flagMerge, "squash": flagSquash, "rebase_fast_forward": flagRebase} {
				if set {
					opts.Strategy, n = name, n+1
				}
			}
			if cmd.Flags().Changed("strategy") {
				n++
			}
			if n > 1 {
				return cmdutil.FlagErrorf("only one of --merge, --rebase, --squash or --strategy can be enabled")
			}
			if opts.Strategy != "" && !slices.ContainsFunc(strategies, func(s struct{ name, label, done string }) bool { return s.name == opts.Strategy }) {
				return cmdutil.FlagErrorf("invalid --strategy %q", opts.Strategy)
			}
			if !opts.DisableAuto && opts.Strategy == "" && !opts.IO.CanPrompt() {
				return cmdutil.FlagErrorf("--merge, --rebase, or --squash required when not running interactively")
			}
			opts.DeleteBranchSet = cmd.Flags().Changed("delete-branch")
			if bodyFile != "" {
				b, err := cmdutil.ReadFile(bodyFile, opts.IO.In)
				if err != nil {
					return err
				}
				opts.Body = b
			}
			if runF != nil {
				return runF(opts)
			}
			return mergeRun(cmd.Context(), opts)
		},
	}
	fl := cmd.Flags()
	fl.BoolVarP(&flagMerge, "merge", "m", false, "Merge the commits with the base branch (merge_commit)")
	fl.BoolVarP(&flagSquash, "squash", "s", false, "Squash the commits into one commit and merge it into the base branch")
	fl.BoolVarP(&flagRebase, "rebase", "r", false, "Rebase the commits onto the base branch (rebase_fast_forward)")
	fl.StringVar(&opts.Strategy, "strategy", "", "Bitbucket merge strategy: {merge_commit|squash|fast_forward|squash_fast_forward|rebase_fast_forward|rebase_merge}")
	fl.BoolVarP(&opts.DeleteBranch, "delete-branch", "d", false, "Delete the local and remote branch after merge")
	fl.StringVarP(&opts.Subject, "subject", "t", "", "Subject `text` for the merge commit")
	fl.StringVarP(&opts.Body, "body", "b", "", "Body `text` for the merge commit")
	fl.StringVarP(&bodyFile, "body-file", "F", "", "Read body text from `file` (use \"-\" to read from standard input)")
	fl.BoolVar(&opts.Auto, "auto", false, "Not supported by Bitbucket; see the description")
	fl.BoolVar(&opts.DisableAuto, "disable-auto", false, "Remove the pull request from the merge queue")
	fl.StringVar(&opts.MatchHeadCommit, "match-head-commit", "", "Commit `SHA` that the pull request head must match to allow merge")
	_ = cmd.RegisterFlagCompletionFunc("strategy", cmdutil.FixedCompletion("merge_commit", "squash", "fast_forward", "squash_fast_forward", "rebase_fast_forward", "rebase_merge"))
	return cmd
}

func mergeRun(ctx context.Context, opts *Options) error {
	client, pr, repo, err := opts.Find(ctx, opts.Selector)
	if err != nil {
		return err
	}
	cs := opts.IO.ColorScheme()
	ref := shared.Ref(repo, pr)
	label := fmt.Sprintf("%s (%s)", ref, pr.Title)
	base := pr.Destination.Branch.Name

	if opts.DisableAuto {
		return dequeue(ctx, opts, client, repo, pr, ref)
	}
	switch {
	case pr.State == "MERGED":
		return fmt.Errorf("pull request %s was already merged", label)
	case pr.State != "OPEN":
		return fmt.Errorf("pull request %s is closed and can't be merged", label)
	case pr.Draft:
		return fmt.Errorf("pull request %s is still a draft; mark it ready with: bb pr ready %d", ref, pr.ID)
	}
	if opts.MatchHeadCommit != "" {
		head := ""
		if pr.Source.Commit != nil {
			head = pr.Source.Commit.Hash
		}
		// Bitbucket returns abbreviated hashes, so either may be a prefix of the other.
		matches := head != "" && (strings.HasPrefix(opts.MatchHeadCommit, head) || strings.HasPrefix(head, opts.MatchHeadCommit))
		if !matches {
			return fmt.Errorf("head commit of %s is %s, not %s", ref, head, opts.MatchHeadCommit)
		}
	}

	branch, err := client.GetBranch(ctx, repo.Workspace, repo.Name, base)
	if err != nil {
		return err
	}
	interactive := opts.Strategy == ""
	if interactive {
		if opts.Strategy, err = promptStrategy(opts, branch); err != nil {
			return err
		}
	} else if len(branch.MergeStrategies) > 0 && !slices.Contains(branch.MergeStrategies, opts.Strategy) {
		return fmt.Errorf("the %s merge strategy is not allowed for %s; allowed: %s", opts.Strategy, base, strings.Join(branch.MergeStrategies, ", "))
	}

	checks, err := client.MergeabilityChecks(ctx, repo.Workspace, repo.Name, pr.ID)
	if err != nil {
		return err
	}
	var blocking []string
	for _, c := range checks {
		if c.Blocking {
			blocking = append(blocking, "  - "+checkName(c))
		}
	}
	if len(blocking) > 0 {
		return fmt.Errorf("pull request %s is not mergeable:\n%s", ref, strings.Join(blocking, "\n"))
	}

	if interactive {
		if err := promptFinish(opts); err != nil {
			return err
		}
	}

	params := map[string]any{"merge_strategy": opts.Strategy}
	if opts.DeleteBranch {
		params["close_source_branch"] = true
	}
	if msg := commitMessage(opts.Subject, opts.Body); msg != "" {
		params["message"] = msg
	}
	result, err := client.MergePullRequest(ctx, repo.Workspace, repo.Name, pr.ID, params)
	if err != nil {
		return err
	}
	if result.Queued {
		fmt.Fprintf(opts.IO.ErrOut, "%s Pull request %s will be added to the merge queue for %s when ready\n", cs.SuccessIcon(), ref, base)
		return nil
	}
	_, done := strategyInfo(opts.Strategy)
	fmt.Fprintf(opts.IO.ErrOut, "%s %s pull request %s\n", cs.SuccessIcon(), done, label)

	if opts.DeleteBranch {
		msg, err := shared.DeleteLocalBranch(ctx, opts.GitClient, pr.Source.Branch.Name, base)
		if err != nil {
			return err
		}
		if msg != "" {
			fmt.Fprintf(opts.IO.ErrOut, "%s %s\n", cs.SuccessIcon(), msg)
		}
	}
	return nil
}

func checkName(c bitbucket.MergeabilityCheck) string {
	if c.Key != "" {
		return c.Key
	}
	return c.Type
}

func commitMessage(subject, body string) string {
	switch {
	case subject != "" && body != "":
		return subject + "\n\n" + body
	case subject != "":
		return subject
	}
	return body
}

func promptStrategy(opts *Options, branch *bitbucket.Branch) (string, error) {
	allowed := branch.MergeStrategies
	if len(allowed) == 0 {
		for _, s := range strategies {
			allowed = append(allowed, s.name)
		}
	}
	labels := make([]string, len(allowed))
	def := ""
	for i, name := range allowed {
		labels[i], _ = strategyInfo(name)
		if name == branch.DefaultMergeStrategy {
			def = labels[i]
		}
	}
	if def == "" {
		def = labels[0]
	}
	i, err := opts.Prompter.Select("What merge method would you like to use?", def, labels)
	if err != nil {
		return "", err
	}
	return allowed[i], nil
}

func promptFinish(opts *Options) error {
	if !opts.DeleteBranchSet {
		del, err := opts.Prompter.Confirm("Delete the branch on Bitbucket?", false)
		if err != nil {
			return err
		}
		opts.DeleteBranch = del
	}
	for {
		choices := []string{"Submit", "Edit commit message", "Cancel"}
		i, err := opts.Prompter.Select("What's next?", choices[0], choices)
		if err != nil {
			return err
		}
		switch choices[i] {
		case "Submit":
			return nil
		case "Cancel":
			return cmdutil.ErrCancel
		}
		cfg, _ := opts.Config()
		text, err := cmdutil.EditText(opts.IO, cmdutil.EditorCommand(cfg), commitMessage(opts.Subject, opts.Body))
		if err != nil {
			return err
		}
		opts.Subject, opts.Body, _ = strings.Cut(strings.TrimSpace(text), "\n")
		opts.Body = strings.TrimSpace(opts.Body)
	}
}

func dequeue(ctx context.Context, opts *Options, client *bitbucket.Client, repo bbrepo.Repo, pr *bitbucket.PullRequest, ref string) error {
	base := pr.Destination.Branch.Name
	if !pr.Queued {
		return fmt.Errorf("pull request %s is not in a merge queue", ref)
	}
	queues, err := client.MergeQueues(ctx, repo.Workspace, repo.Name)
	if err != nil {
		return err
	}
	for _, q := range queues {
		if q.Branch.Name == base {
			if err := client.Dequeue(ctx, repo.Workspace, repo.Name, q.UUID, pr.ID); err != nil {
				return err
			}
			fmt.Fprintf(opts.IO.ErrOut, "%s Removed pull request %s from the merge queue for %s\n", opts.IO.ColorScheme().SuccessIcon(), ref, base)
			return nil
		}
	}
	return errors.New("no merge queue found for " + base + " (pull request #" + strconv.Itoa(pr.ID) + ")")
}
