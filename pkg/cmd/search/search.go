// Package search is `bb search`.
package search

import (
	"errors"
	"strings"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func NewCmdSearch(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "search <command>",
		Short: "Search for repositories, pull requests, and code",
		Long: heredoc.Doc(`
			Search across a Bitbucket workspace: your default workspace, or ` + "`--workspace`" + `.

			Code search uses Bitbucket's code search. Repositories and pull requests are searched by
			name, title and description, as Bitbucket has no general search for them.
		`),
	}
	cmd.AddCommand(newCmdCode(f), newCmdRepos(f), newCmdPRs(f), newCmdCommits(), newCmdIssues())
	return cmd
}

// target resolves the workspace (and repository, if -R was given) to search.
func target(f *cmdutil.Factory, workspace, repo string) (string, *bbrepo.Repo, error) {
	cfg, err := f.Config()
	if err != nil {
		return "", nil, err
	}
	if repo != "" {
		r, err := bbrepo.FromFullName(repo, firstNonEmpty(workspace, cfg.Get("default_workspace")))
		if err != nil {
			return "", nil, err
		}
		return r.Workspace, &r, nil
	}
	ws := firstNonEmpty(workspace, cfg.Get("default_workspace"))
	if ws == "" {
		return "", nil, errors.New("no workspace given and no default workspace set; use --workspace or set BB_WORKSPACE")
	}
	return ws, nil, nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func client(f *cmdutil.Factory, workspace string) (*bitbucket.Client, error) {
	httpClient, err := f.HttpClient(workspace)
	if err != nil {
		return nil, err
	}
	return bitbucket.NewClient(httpClient), nil
}

func newCmdCommits() *cobra.Command {
	return &cobra.Command{
		Use:                "commits",
		Short:              "Not supported: Bitbucket has no commit search",
		Hidden:             true,
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return errors.New("Bitbucket's API has no commit search") //nolint:staticcheck // proper noun
		},
	}
}

func newCmdIssues() *cobra.Command {
	return &cobra.Command{
		Use:                "issues",
		Short:              "Not supported: Bitbucket Cloud removed issues",
		Hidden:             true,
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return errors.New("Bitbucket Cloud removed its issue tracker on 20 August 2026; track issues in Jira instead") //nolint:staticcheck // proper noun
		},
	}
}

// joinQuery ANDs BBQL conditions.
func joinQuery(conds []string) string { return strings.Join(conds, " AND ") }
