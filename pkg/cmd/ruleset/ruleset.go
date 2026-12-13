// Package ruleset is `bb ruleset`: a repository's branch restrictions.
package ruleset

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/iostreams"
	"github.com/cli/go-gh/v2/pkg/tableprinter"
	"github.com/cli/go-gh/v2/pkg/text"
	"github.com/spf13/cobra"
)

const projectNote = "Rules inherited from the project aren't included, as Bitbucket's API leaves them out."

func NewCmdRuleset(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "ruleset <command>",
		Aliases: []string{"rs"},
		Short:   "View info about repo rulesets",
		Long: heredoc.Docf(`
			View a repository's branch restrictions: who can push or merge, and what a pull
			request needs first. Bitbucket keeps a set of them for each branch pattern or type.

			%s
			Viewing any needs admin access to the repository.
		`, projectNote),
		Example: heredoc.Doc(`
			$ bb ruleset list
			$ bb ruleset view main
			$ bb ruleset check my-branch
		`),
	}
	cmdutil.EnableRepoOverride(cmd, f)
	cmd.AddCommand(newCmdList(f), newCmdView(f), newCmdCheck(f))
	return cmd
}

func setup(f *cmdutil.Factory) (*bitbucket.Client, bbrepo.Repo, error) {
	repo, err := f.BaseRepo()
	if err != nil {
		return nil, repo, err
	}
	httpClient, err := f.HttpClient(repo.Workspace)
	if err != nil {
		return nil, repo, err
	}
	return bitbucket.NewClient(httpClient), repo, nil
}

func load(ctx context.Context, client *bitbucket.Client, repo bbrepo.Repo) ([]ruleset, error) {
	all, err := client.ListBranchRestrictions(ctx, repo.Workspace, repo.Name)
	return group(all), err
}

// openSettings opens the only page Bitbucket has for restrictions.
func openSettings(f *cmdutil.Factory) error {
	repo, err := f.BaseRepo()
	if err != nil {
		return err
	}
	u := repo.URL() + "/admin/branch-restrictions"
	if f.IOStreams.IsStderrTTY() {
		fmt.Fprintf(f.IOStreams.ErrOut, "Opening %s in your browser.\n", strings.TrimPrefix(u, "https://"))
	}
	return f.Browser.Browse(u)
}

func printRules(ios *iostreams.IOStreams, rules []bitbucket.BranchRestriction, from []string) {
	for i := range rules {
		fmt.Fprintf(ios.Out, "- %s\n", describe(&rules[i]))
		if from != nil {
			fmt.Fprintf(ios.Out, "  (configured in ruleset %s)\n", from[i])
		}
	}
	if onlyWarn(rules) {
		fmt.Fprintf(ios.Out, "\n%s Merge checks only warn here: people can still merge without meeting them\n", ios.ColorScheme().WarningIcon())
	}
}

var fields = []string{"branchType", "name", "pattern", "rules"}

func (s ruleset) ExportData(fs []string) map[string]any {
	data := map[string]any{}
	for _, f := range fs {
		switch f {
		case "branchType":
			data[f] = s.BranchType
		case "name":
			data[f] = s.Name
		case "pattern":
			data[f] = s.Pattern
		case "rules":
			rules := make([]map[string]any, len(s.Rules))
			for i := range s.Rules {
				r := &s.Rules[i]
				users, groups := make([]string, len(r.Users)), make([]string, len(r.Groups))
				for j, u := range r.Users {
					users[j] = u.Nickname
				}
				for j, g := range r.Groups {
					groups[j] = g.Slug
				}
				rules[i] = map[string]any{"id": r.ID, "type": r.Kind, "value": r.Value, "users": users, "groups": groups, "description": describe(r)}
			}
			data[f] = rules
		}
	}
	return data
}

func newCmdList(f *cmdutil.Factory) *cobra.Command {
	var web bool
	var exporter *cmdutil.Exporter
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List rulesets for a repository",
		Long: heredoc.Docf(`
			List the branch patterns and types that have restrictions.

			A name such as "type: feature" is for the branches of that type in the repository's
			branching model.

			%s
		`, projectNote),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if web {
				return openSettings(f)
			}
			client, repo, err := setup(f)
			if err != nil {
				return err
			}
			sets, err := load(cmd.Context(), client, repo)
			if err != nil {
				return err
			}
			if exporter != nil {
				items := make([]cmdutil.Exportable, len(sets))
				for i := range sets {
					items[i] = sets[i]
				}
				return exporter.Write(f.IOStreams, items)
			}
			if len(sets) == 0 {
				return cmdutil.NewNoResultsError("no rulesets found in " + repo.FullName() + "\n" + projectNote)
			}
			ios := f.IOStreams
			isTTY := ios.IsStdoutTTY()
			if isTTY {
				fmt.Fprintf(ios.Out, "\nShowing %s in %s\n\n", text.Pluralize(len(sets), "ruleset"), repo.FullName())
			}
			tp := tableprinter.New(ios.Out, isTTY, ios.TerminalWidth())
			tp.AddHeader([]string{"NAME", "RULES"})
			for i := range sets {
				tp.AddField(sets[i].Name, tableprinter.WithColor(ios.ColorScheme().Bold))
				tp.AddField(strconv.Itoa(len(sets[i].Rules)))
				tp.EndRow()
			}
			return tp.Render()
		},
	}
	cmd.Flags().BoolVarP(&web, "web", "w", false, "Open the list of rulesets in the web browser")
	cmdutil.AddJSONFlags(cmd, &exporter, fields)
	return cmd
}

func newCmdView(f *cmdutil.Factory) *cobra.Command {
	var web bool
	cmd := &cobra.Command{
		Use:   "view [<name>]",
		Short: "View information about a ruleset",
		Long: heredoc.Docf(`
			View the restrictions on a branch pattern or type.

			Give its name as %[1]sbb ruleset list%[1]s shows it, such as "main", "release/*" or
			"type: feature". Without one, you are asked to pick from the list. To see everything
			that applies to a branch, use %[1]sbb ruleset check%[1]s.
		`, "`"),
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if web {
				return openSettings(f)
			}
			if len(args) == 0 && !f.IOStreams.CanPrompt() {
				return cmdutil.FlagErrorf("a ruleset name must be provided when not running interactively")
			}
			client, repo, err := setup(f)
			if err != nil {
				return err
			}
			sets, err := load(cmd.Context(), client, repo)
			if err != nil {
				return err
			}
			if len(sets) == 0 {
				return fmt.Errorf("no rulesets found in %s", repo.FullName())
			}
			names := make([]string, len(sets))
			found := -1
			for i := range sets {
				names[i] = sets[i].Name
				if len(args) > 0 && names[i] == args[0] {
					found = i
				}
			}
			if len(args) == 0 {
				if found, err = f.Prompter.Select("Which ruleset would you like to view?", names[0], names); err != nil {
					return err
				}
			}
			if found < 0 {
				return fmt.Errorf("no ruleset named %q in %s; rulesets: %s", args[0], repo.FullName(), strings.Join(names, ", "))
			}
			fmt.Fprintf(f.IOStreams.Out, "%s\n\n", f.IOStreams.ColorScheme().Bold(names[found]))
			printRules(f.IOStreams, sets[found].Rules, nil)
			return nil
		},
	}
	cmd.Flags().BoolVarP(&web, "web", "w", false, "Open the repository's branch restrictions in the browser")
	return cmd
}

func newCmdCheck(f *cmdutil.Factory) *cobra.Command {
	var web, useDefault bool
	cmd := &cobra.Command{
		Use:   "check [<branch>]",
		Short: "View rules that would apply to a given branch",
		Long: heredoc.Docf(`
			View the rules that apply to a branch, from every pattern and type that matches it.

			The branch doesn't need to exist. Without one, the current branch is used;
			%[1]s--default%[1]s is for the repository's main branch.

			%[2]s
		`, "`", projectNote),
		Example: heredoc.Doc(`
			# View all rules that apply to the current branch
			$ bb ruleset check

			# View all rules that apply to a branch named "my-branch" in a different repository
			$ bb ruleset check my-branch --repo workspace/repo

			# View all rules that apply to the main branch
			$ bb ruleset check --default
		`),
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: cmdutil.CompleteBranches(f),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cmdutil.MutuallyExclusive("specify only one of `--default` or a branch name", useDefault, len(args) > 0); err != nil {
				return err
			}
			if web {
				return openSettings(f)
			}
			ctx := cmd.Context()
			client, repo, err := setup(f)
			if err != nil {
				return err
			}
			var branch string
			switch {
			case len(args) > 0:
				branch = args[0]
			case useDefault:
				r, err := client.GetRepository(ctx, repo.Workspace, repo.Name)
				if err != nil {
					return err
				}
				branch = r.DefaultBranch()
			default:
				if branch, err = f.GitClient.CurrentBranch(ctx); err != nil {
					return fmt.Errorf("could not determine the current branch: %w", err)
				}
			}
			sets, err := load(ctx, client, repo)
			if err != nil {
				return err
			}
			rules, from, err := applying(ctx, client, repo, sets, branch)
			if err != nil {
				return err
			}
			ios := f.IOStreams
			verb := "apply"
			if len(rules) == 1 {
				verb = "applies"
			}
			fmt.Fprintf(ios.Out, "%s %s to branch %s in repo %s\n\n", text.Pluralize(len(rules), "rule"), verb, ios.ColorScheme().Bold(branch), repo.FullName())
			printRules(ios, rules, from)
			if ios.IsStderrTTY() {
				fmt.Fprintf(ios.ErrOut, "\n%s\n", ios.ColorScheme().Muted(projectNote))
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&useDefault, "default", false, "Check rules on default branch")
	cmd.Flags().BoolVarP(&web, "web", "w", false, "Open the repository's branch restrictions in the browser")
	return cmd
}

// applying returns the rules that match branch, and the ruleset each is from.
func applying(ctx context.Context, client *bitbucket.Client, repo bbrepo.Repo, sets []ruleset, branch string) ([]bitbucket.BranchRestriction, []string, error) {
	var rules []bitbucket.BranchRestriction
	var from []string
	var model *bitbucket.BranchingModel
	for _, s := range sets {
		match := s.BranchType == "" && bitbucket.MatchBranchPattern(s.Pattern, branch)
		if s.BranchType != "" {
			if model == nil {
				var err error
				if model, err = client.EffectiveBranchingModel(ctx, repo.Workspace, repo.Name); err != nil {
					return nil, nil, err
				}
			}
			match = model.IsType(branch, s.BranchType)
		}
		if !match {
			continue
		}
		for _, r := range s.Rules {
			rules = append(rules, r)
			from = append(from, s.Name)
		}
	}
	return rules, from, nil
}
