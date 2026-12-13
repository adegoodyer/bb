package api

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/bitbucket"
)

var placeholderRE = regexp.MustCompile(`\{(workspace|owner|repo|branch)\}`)

// fillPlaceholders replaces {workspace} (alias {owner}), {repo} and {branch} in path,
// resolving the repository only when a placeholder needs it.
func fillPlaceholders(ctx context.Context, path string, opts *Options) (string, error) {
	if !placeholderRE.MatchString(path) {
		return path, nil
	}
	var repo *bbrepo.Repo
	var fillErr error
	filled := placeholderRE.ReplaceAllStringFunc(path, func(m string) string {
		if fillErr != nil {
			return m
		}
		name := m[1 : len(m)-1]
		if name == "branch" {
			branch, err := opts.GitClient.CurrentBranch(ctx)
			if err != nil {
				fillErr = fmt.Errorf("unable to determine an appropriate value for the 'branch' placeholder: %w", err)
				return m
			}
			return url.PathEscape(branch)
		}
		if repo == nil {
			r, err := opts.BaseRepo()
			if err != nil {
				fillErr = err
				return m
			}
			repo = &r
		}
		if name == "repo" {
			return url.PathEscape(repo.Name)
		}
		return url.PathEscape(repo.Workspace)
	})
	return filled, fillErr
}

var workspacePathRE = regexp.MustCompile(`^(?:repositories|workspaces|snippets|user/workspaces)/([^/?]+)`)

// pathWorkspace returns the workspace an endpoint is under, or "" for one that
// isn't, such as "user".
func pathWorkspace(path string) string {
	path = strings.TrimPrefix(strings.TrimPrefix(path, bitbucket.DefaultBaseURL), "/")
	m := workspacePathRE.FindStringSubmatch(path)
	if m == nil {
		return ""
	}
	ws, err := url.PathUnescape(m[1])
	if err != nil {
		return m[1]
	}
	return ws
}
