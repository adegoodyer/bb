// Package edit is `bb repo edit`.
package edit

import (
	"context"
	"fmt"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

var fieldLabels = []string{"Description", "Home Page URL", "Default Branch Name", "Visibility", "Issues", "Wiki", "Fork policy", "Project"}

func NewCmdEdit(f *cmdutil.Factory) *cobra.Command {
	var (
		description, homepage, defaultBranch, visibility, forkPolicy, language, project string
		issues, wiki, accept                                                            bool
	)
	cmd := &cobra.Command{
		Use:   "edit [<repository>]",
		Short: "Edit repository settings",
		Long: heredoc.Doc(`
			Edit repository settings.

			With no argument, the current repository is edited. Without flags, in a terminal,
			you are asked which settings to edit.

			Editing requires the admin:repository:bitbucket scope.
		`),
		Example: heredoc.Doc(`
			$ bb repo edit --description "Makes widgets" --homepage https://widgets.example
			$ bb repo edit acme/widgets --visibility private --accept-visibility-change-consequences
			$ bb repo edit --enable-issues=false --fork-policy no_public_forks
		`),
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: cmdutil.CompleteRepoArg(f),
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			body := map[string]any{}
			set := func(name string, apply func()) {
				if fl.Changed(name) {
					apply()
				}
			}
			set("description", func() { body["description"] = description })
			set("homepage", func() { body["website"] = homepage })
			set("default-branch", func() { body["mainbranch"] = map[string]any{"name": defaultBranch} })
			set("enable-issues", func() { body["has_issues"] = issues })
			set("enable-wiki", func() { body["has_wiki"] = wiki })
			set("fork-policy", func() { body["fork_policy"] = forkPolicy })
			set("language", func() { body["language"] = language })
			set("project", func() { body["project"] = map[string]any{"key": project} })
			if fl.Changed("visibility") {
				if !accept {
					return cmdutil.FlagErrorf("use of --visibility flag requires --accept-visibility-change-consequences flag")
				}
				if visibility != "public" && visibility != "private" {
					return cmdutil.FlagErrorf("invalid --visibility value %q; Bitbucket supports public or private", visibility)
				}
				body["is_private"] = visibility == "private"
			}
			if len(body) == 0 && !f.IOStreams.CanPrompt() {
				return cmdutil.FlagErrorf("specify properties to edit when not running interactively")
			}
			return editRun(cmd.Context(), f, args, body)
		},
	}
	fl := cmd.Flags()
	fl.StringVarP(&description, "description", "d", "", "Description of the repository")
	fl.StringVarP(&homepage, "homepage", "h", "", "Repository home page `URL`")
	fl.StringVar(&defaultBranch, "default-branch", "", "Set the default branch `name` for the repository")
	fl.StringVar(&visibility, "visibility", "", "Change the visibility of the repository to {public,private}")
	fl.BoolVar(&accept, "accept-visibility-change-consequences", false, "Accept the consequences of changing the repository visibility")
	fl.BoolVar(&issues, "enable-issues", false, "Enable issues in the repository")
	fl.BoolVar(&wiki, "enable-wiki", false, "Enable wiki in the repository")
	fl.StringVar(&forkPolicy, "fork-policy", "", "Fork policy: {allow_forks|no_public_forks|no_forks}")
	fl.StringVar(&language, "language", "", "Primary language of the repository")
	fl.StringVar(&project, "project", "", "Move the repository to the project with this `key`")
	_ = cmd.RegisterFlagCompletionFunc("visibility", cmdutil.FixedCompletion("public", "private"))
	_ = cmd.RegisterFlagCompletionFunc("fork-policy", cmdutil.FixedCompletion("allow_forks", "no_public_forks", "no_forks"))
	_ = cmd.RegisterFlagCompletionFunc("default-branch", cmdutil.CompleteBranches(f))
	return cmd
}

func editRun(ctx context.Context, f *cmdutil.Factory, args []string, body map[string]any) error {
	var repo bbrepo.Repo
	var err error
	if len(args) > 0 {
		cfg, err := f.Config()
		if err != nil {
			return err
		}
		if repo, err = bbrepo.FromFullName(args[0], cfg.Get("default_workspace")); err != nil {
			return err
		}
	} else if repo, err = f.BaseRepo(); err != nil {
		return err
	}
	httpClient, err := f.HttpClient()
	if err != nil {
		return err
	}
	client := bitbucket.NewClient(httpClient)
	if len(body) == 0 {
		current, err := client.GetRepository(ctx, repo.Workspace, repo.Name)
		if err != nil {
			return err
		}
		if err := prompt(f, current, body); err != nil {
			return err
		}
	}
	if _, err := client.UpdateRepository(ctx, repo.Workspace, repo.Name, body); err != nil {
		return err
	}
	if f.IOStreams.IsStdoutTTY() {
		fmt.Fprintf(f.IOStreams.Out, "%s Edited repository %s\n", f.IOStreams.ColorScheme().SuccessIcon(), repo.FullName())
	}
	return nil
}

func prompt(f *cmdutil.Factory, r *bitbucket.Repository, body map[string]any) error {
	p := f.Prompter
	picked, err := p.MultiSelect("What do you want to edit?", nil, fieldLabels)
	if err != nil {
		return err
	}
	onOff := func(label string, current bool) (bool, error) {
		return p.Confirm(label, current)
	}
	for _, i := range picked {
		switch fieldLabels[i] {
		case "Description":
			v, err := p.Input("Description of the repository", r.Description)
			if err != nil {
				return err
			}
			body["description"] = v
		case "Home Page URL":
			v, err := p.Input("Repository home page URL", r.Website)
			if err != nil {
				return err
			}
			body["website"] = v
		case "Default Branch Name":
			v, err := p.Input("Default branch name", r.DefaultBranch())
			if err != nil {
				return err
			}
			body["mainbranch"] = map[string]any{"name": v}
		case "Visibility":
			opts := []string{"public", "private"}
			def := "public"
			if r.IsPrivate {
				def = "private"
			}
			j, err := p.Select("Visibility", def, opts)
			if err != nil {
				return err
			}
			ok, err := p.Confirm(fmt.Sprintf("Change %s's visibility to %s?", r.NameWithOwner(), opts[j]), false)
			if err != nil {
				return err
			}
			if ok {
				body["is_private"] = opts[j] == "private"
			}
		case "Issues":
			v, err := onOff("Enable issues?", r.HasIssues)
			if err != nil {
				return err
			}
			body["has_issues"] = v
		case "Wiki":
			v, err := onOff("Enable wiki?", r.HasWiki)
			if err != nil {
				return err
			}
			body["has_wiki"] = v
		case "Fork policy":
			opts := []string{"allow_forks", "no_public_forks", "no_forks"}
			j, err := p.Select("Fork policy", r.ForkPolicy, opts)
			if err != nil {
				return err
			}
			body["fork_policy"] = opts[j]
		case "Project":
			def := ""
			if r.Project != nil {
				def = r.Project.Key
			}
			v, err := p.Input("Project key", def)
			if err != nil {
				return err
			}
			body["project"] = map[string]any{"key": v}
		}
	}
	return nil
}
