package cmdutil

import (
	"context"
	"strings"
	"time"

	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/spf13/cobra"
)

type completionFunc = func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective)

// completionTimeout bounds API calls made while the user waits on Tab.
const completionTimeout = 2 * time.Second

func filterPrefix(values []string, prefix string) []string {
	var out []string
	for _, v := range values {
		if strings.HasPrefix(v, prefix) {
			out = append(out, v)
		}
	}
	return out
}

// FixedCompletion completes from a fixed list of values.
func FixedCompletion(values ...string) completionFunc {
	return func(_ *cobra.Command, _ []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return filterPrefix(values, toComplete), cobra.ShellCompDirectiveNoFileComp
	}
}

// CompleteAccounts completes the emails of the stored accounts.
func CompleteAccounts(f *Factory) completionFunc {
	return func(_ *cobra.Command, _ []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		cfg, err := f.Config()
		if err != nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		var ids []string
		for _, a := range cfg.Accounts() {
			ids = append(ids, a.ID())
		}
		return filterPrefix(ids, toComplete), cobra.ShellCompDirectiveNoFileComp
	}
}

// CompleteBranches completes local git branch names.
func CompleteBranches(f *Factory) completionFunc {
	return func(cmd *cobra.Command, _ []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		out, err := f.GitClient.Output(cmd.Context(), "for-each-ref", "--format=%(refname:short)", "refs/heads/")
		if err != nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return filterPrefix(strings.Split(out, "\n"), toComplete), cobra.ShellCompDirectiveNoFileComp
	}
}

// CompleteRepos completes WORKSPACE/REPO from the default workspace's recent repositories.
func CompleteRepos(f *Factory) completionFunc {
	return func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		cfg, err := f.Config()
		if err != nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		workspace := cfg.Get("default_workspace")
		if ws, _, ok := strings.Cut(toComplete, "/"); ok {
			workspace = ws
		}
		if workspace == "" {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		httpClient, err := f.HttpClient(workspace)
		if err != nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		ctx, cancel := context.WithTimeout(context.Background(), completionTimeout)
		defer cancel()
		repos, _, err := bitbucket.NewClient(httpClient).ListRepositories(ctx, workspace, bitbucket.ListRepositoriesOptions{Limit: 50}) // one page, well inside the timeout
		if err != nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		names := make([]string, len(repos))
		for i := range repos {
			names[i] = repos[i].NameWithOwner()
		}
		return filterPrefix(names, toComplete), cobra.ShellCompDirectiveNoFileComp
	}
}

// CompleteRepoArg completes the first positional argument with repositories.
func CompleteRepoArg(f *Factory) completionFunc {
	repos := CompleteRepos(f)
	return func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) > 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return repos(cmd, args, toComplete)
	}
}
