// Package shared holds helpers for run and workflow commands.
package shared

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/iostreams"
)

// Symbol is gh's status mark: ✓ success, X failure, * running or queued, - cancelled/skipped.
func Symbol(cs *iostreams.ColorScheme, status, conclusion string) (string, func(string) string) {
	switch {
	case status != "completed":
		return "*", cs.Yellow
	case conclusion == "success":
		return "✓", cs.Green
	case conclusion == "cancelled" || conclusion == "skipped" || conclusion == "stale":
		return "-", cs.Muted
	}
	return "X", cs.Red
}

var runURLRE = regexp.MustCompile(`/pipelines/results/(\d+)`)

// RunID normalises "#42", "42", a run URL or a {uuid} to what GetPipeline accepts.
func RunID(arg string) string {
	if m := runURLRE.FindStringSubmatch(arg); m != nil {
		return m[1]
	}
	return strings.TrimPrefix(arg, "#")
}

// FindRun fetches the run given as arg, with a friendlier not-found error.
func FindRun(ctx context.Context, client *bitbucket.Client, repo bbrepo.Repo, arg string) (*bitbucket.Pipeline, error) {
	run, err := client.GetPipeline(ctx, repo.Workspace, repo.Name, RunID(arg))
	if errors.Is(err, bitbucket.ErrRunNotFound) {
		return nil, fmt.Errorf("could not find run %s in %s", arg, repo.FullName())
	}
	return run, err
}

// SelectRun asks the user to pick one of the recent runs.
func SelectRun(ctx context.Context, client *bitbucket.Client, repo bbrepo.Repo, p cmdutil.Prompter, cs *iostreams.ColorScheme) (*bitbucket.Pipeline, error) {
	runs, err := client.ListPipelines(ctx, repo.Workspace, repo.Name, nil, 10, nil)
	if err != nil {
		return nil, err
	}
	if len(runs) == 0 {
		return nil, fmt.Errorf("found no runs in %s", repo.FullName())
	}
	labels := make([]string, len(runs))
	plain := &iostreams.ColorScheme{}
	for i := range runs {
		status, conclusion := runs[i].GHStatus()
		mark, _ := Symbol(plain, status, conclusion)
		labels[i] = fmt.Sprintf("%s %s [%s] #%d", mark, runs[i].Name(), runs[i].Branch(), runs[i].BuildNumber)
	}
	i, err := p.Select("Select a run", labels[0], labels)
	if err != nil {
		return nil, err
	}
	return &runs[i], nil
}
