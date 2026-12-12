package shared

import (
	"context"

	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/bitbucket"
)

// FillForExport makes the extra API calls that the requested --json fields need.
func FillForExport(ctx context.Context, client *bitbucket.Client, repo bbrepo.Repo, prs []bitbucket.PullRequest, fields []string) error {
	for i := range prs {
		pr := &prs[i]
		if bitbucket.NeedsDiffstat(fields) && pr.Diffstat == nil {
			ds, err := client.Diffstat(ctx, repo.Workspace, repo.Name, pr.ID)
			if err != nil {
				return err
			}
			pr.Diffstat = ds
		}
		if bitbucket.NeedsComments(fields) && pr.Comments == nil {
			comments, err := client.Comments(ctx, repo.Workspace, repo.Name, pr.ID)
			if err != nil {
				return err
			}
			pr.Comments = comments
		}
	}
	return nil
}
