// Package gist is `bb gist` (alias `bb snippet`): Bitbucket Snippets.
package gist

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func NewCmdGist(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "gist <command>",
		Aliases: []string{"snippet", "snippets"},
		Short:   "Manage snippets",
		Long: heredoc.Doc(`
			Work with Bitbucket Snippets.

			A snippet can be given as its ID, as WORKSPACE/ID, or by its URL. Without a workspace,
			the default workspace is used.
		`),
		GroupID: "core",
	}
	cmd.AddCommand(newCmdList(f), newCmdView(f), newCmdCreate(f), newCmdEdit(f), newCmdRename(f), newCmdDelete(f), newCmdClone(f))
	return cmd
}

var snippetURLRE = regexp.MustCompile(`bitbucket\.org/(?:snippets/)?([^/]+)/(?:workspace/snippets/)?([^/.]+)`)

// ref is a snippet's workspace and ID.
type ref struct{ Workspace, ID string }

func parseRef(f *cmdutil.Factory, arg string) (ref, error) {
	if strings.Contains(arg, "://") {
		if m := snippetURLRE.FindStringSubmatch(arg); m != nil {
			return ref{m[1], m[2]}, nil
		}
		return ref{}, fmt.Errorf("invalid snippet URL: %s", arg)
	}
	if ws, id, ok := strings.Cut(arg, "/"); ok {
		return ref{ws, id}, nil
	}
	ws, err := defaultWorkspace(f, "")
	return ref{ws, arg}, err
}

func defaultWorkspace(f *cmdutil.Factory, flag string) (string, error) {
	if flag != "" {
		return flag, nil
	}
	if cfg, err := f.Config(); err == nil {
		if ws := cfg.Get("default_workspace"); ws != "" {
			return ws, nil
		}
	}
	return "", fmt.Errorf("no workspace given and no default workspace set; use --workspace or set BB_WORKSPACE")
}

func client(f *cmdutil.Factory, workspace string) (*bitbucket.Client, error) {
	httpClient, err := f.HttpClient(workspace)
	if err != nil {
		return nil, err
	}
	return bitbucket.NewClient(httpClient), nil
}

// selectSnippet asks the user to pick one of the workspace's snippets.
func selectSnippet(ctx context.Context, f *cmdutil.Factory) (ref, error) {
	ws, err := defaultWorkspace(f, "")
	if err != nil {
		return ref{}, err
	}
	c, err := client(f, ws)
	if err != nil {
		return ref{}, err
	}
	snippets, err := c.ListSnippets(ctx, ws, 30)
	if err != nil {
		return ref{}, err
	}
	if len(snippets) == 0 {
		return ref{}, fmt.Errorf("no gists found in %s", ws)
	}
	labels := make([]string, len(snippets))
	for i, s := range snippets {
		labels[i] = fmt.Sprintf("%s (%s)", title(&s), s.ID)
	}
	i, err := f.Prompter.Select("Select a gist", labels[0], labels)
	if err != nil {
		return ref{}, err
	}
	return ref{ws, snippets[i].ID}, nil
}

func title(s *bitbucket.Snippet) string {
	if s.Title != "" {
		return s.Title
	}
	if names := s.FileNames(); len(names) > 0 {
		return names[0]
	}
	return s.ID
}

func visibility(s *bitbucket.Snippet) string {
	if s.IsPrivate {
		return "secret"
	}
	return "public"
}
