// Package status is `bb status`.
package status

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/iostreams"
	"github.com/spf13/cobra"
)

func NewCmdStatus(f *cmdutil.Factory) *cobra.Command {
	var workspace string
	var exclude []string
	var limit int
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Print information about relevant pull requests across repositories",
		Long: heredoc.Doc(`
			Show your open pull requests across a workspace, and pull requests where you are a
			reviewer.

			Bitbucket has no workspace-wide query for review requests, so bb checks the most
			recently updated repositories (20 by default; change with ` + "`--limit`" + `).
		`),
		Example: heredoc.Doc(`
			$ bb status
			$ bb status --workspace acme --exclude acme/legacy
		`),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if org, _ := cmd.Flags().GetString("org"); org != "" {
				workspace = org
			}
			if limit < 1 {
				return cmdutil.FlagErrorf("invalid limit: %d", limit)
			}
			return statusRun(cmd.Context(), f, workspace, exclude, limit)
		},
	}
	cmd.Flags().StringVarP(&workspace, "workspace", "w", "", "Report status within a workspace (default: your default workspace)")
	cmd.Flags().StringP("org", "o", "", "Alias of --workspace")
	cmd.Flags().StringSliceVarP(&exclude, "exclude", "e", nil, "Comma separated list of repos to exclude in workspace/name format")
	cmd.Flags().IntVarP(&limit, "limit", "L", 20, "Number of recently updated repositories to check for review requests")
	return cmd
}

func statusRun(ctx context.Context, f *cmdutil.Factory, workspace string, exclude []string, limit int) error {
	if workspace == "" {
		if cfg, err := f.Config(); err == nil {
			workspace = cfg.Get("default_workspace")
		}
	}
	if workspace == "" {
		return errors.New("no workspace given and no default workspace set; use --workspace or set BB_WORKSPACE")
	}
	httpClient, err := f.HttpClient(workspace)
	if err != nil {
		return err
	}
	client := bitbucket.NewClient(httpClient)
	me, err := client.CurrentUser(ctx)
	if err != nil {
		return err
	}
	excluded := func(fullName string) bool {
		return slices.ContainsFunc(exclude, func(x string) bool { return strings.EqualFold(x, fullName) })
	}

	mine, err := client.UserPullRequests(ctx, workspace, me.UUID, 50)
	if err != nil {
		return err
	}
	mine = slices.DeleteFunc(mine, func(pr bitbucket.PullRequest) bool { return excluded(pr.BaseRepoFullName()) })

	repos, _, err := client.ListRepositories(ctx, workspace, bitbucket.ListRepositoriesOptions{
		Limit: limit,
		Keep:  func(r *bitbucket.Repository) bool { return !excluded(r.NameWithOwner()) },
	})
	if err != nil {
		return err
	}
	var reviews []bitbucket.PullRequest
	q := fmt.Sprintf(`reviewers.uuid = %s AND state = "OPEN"`, strconv.Quote(me.UUID))
	for i := range repos {
		prs, _, err := client.ListPullRequests(ctx, workspace, repos[i].Slug, q, 50)
		if err != nil {
			return err
		}
		reviews = append(reviews, prs...)
	}

	cs := f.IOStreams.ColorScheme()
	out := f.IOStreams.Out
	fmt.Fprintln(out, cs.Bold("Your pull requests in "+workspace))
	printPRs(f.IOStreams, mine)
	fmt.Fprintln(out)
	fmt.Fprintln(out, cs.Bold("Review requests in "+workspace))
	printPRs(f.IOStreams, reviews)
	noun := "repositories"
	if len(repos) == 1 {
		noun = "repository"
	}
	fmt.Fprintf(out, "  %s\n", cs.Muted(fmt.Sprintf("Checked the %d most recently updated %s", len(repos), noun)))
	return nil
}

func printPRs(ios *iostreams.IOStreams, prs []bitbucket.PullRequest) {
	cs := ios.ColorScheme()
	if len(prs) == 0 {
		fmt.Fprintf(ios.Out, "  %s\n", cs.Muted("Nothing here ^_^"))
		return
	}
	refs := make([]string, len(prs))
	width := 0
	for i, pr := range prs {
		refs[i] = fmt.Sprintf("%s#%d", pr.BaseRepoFullName(), pr.ID)
		width = max(width, len(refs[i]))
	}
	for i, pr := range prs {
		fmt.Fprintf(ios.Out, "  %s  %s\n", cs.Cyan(fmt.Sprintf("%-*s", width, refs[i])), pr.Title)
	}
}
