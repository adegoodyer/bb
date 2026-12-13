package shared

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

// CompletePRs completes the PR argument with open pull requests ("12<TAB>title").
func CompletePRs(f *cmdutil.Factory) func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
	return func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) > 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		if r, _ := cmd.Flags().GetString("repo"); r != "" {
			f.RepoOverride = r
		}
		repo, err := f.BaseRepo()
		if err != nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		httpClient, err := f.HttpClient(repo.Workspace)
		if err != nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		prs, _, err := bitbucket.NewClient(httpClient).ListPullRequests(ctx, repo.Workspace, repo.Name, `state = "OPEN"`, 50)
		if err != nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		var out []string
		for _, pr := range prs {
			if id := strconv.Itoa(pr.ID); strings.HasPrefix(id, toComplete) {
				out = append(out, fmt.Sprintf("%s\t%s", id, pr.Title))
			}
		}
		return out, cobra.ShellCompDirectiveNoFileComp
	}
}
