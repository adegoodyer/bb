package shared

import (
	"context"
	"fmt"

	"github.com/adegoodyer/bb/internal/git"
)

// DeleteLocalBranch deletes branch, first switching to base if branch is checked out.
// It reports what it did, or "" when there was no local branch (or no git repo).
func DeleteLocalBranch(ctx context.Context, g *git.Client, branch, base string) (string, error) {
	if !g.HasLocalBranch(ctx, branch) {
		return "", nil
	}
	current, _ := g.CurrentBranch(ctx)
	switched := ""
	if current == branch {
		if err := g.Run(ctx, "checkout", "--quiet", base); err != nil {
			return "", err
		}
		switched = " and switched to branch " + base
	}
	if _, err := g.Output(ctx, "branch", "-D", branch); err != nil {
		return "", err
	}
	return fmt.Sprintf("Deleted branch %s%s", branch, switched), nil
}
