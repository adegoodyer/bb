// Package pipevar holds what `bb secret` and `bb variable` share: both are Bitbucket
// pipeline variables, secured and plain respectively.
package pipevar

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

// Scope is where variables live: a repository, a workspace or a deployment environment.
type Scope struct {
	Path   bitbucket.VariablesPath
	Label  string // for messages, e.g. "acme/widgets" or "workspace acme"
	Client *bitbucket.Client
}

// ScopeFlags are --workspace (alias --org) and --env.
type ScopeFlags struct {
	Workspace string
	Env       string
}

func (s *ScopeFlags) Add(cmd *cobra.Command) {
	cmd.Flags().StringVarP(&s.Workspace, "workspace", "w", "", "Use workspace-level variables in this workspace")
	cmd.Flags().StringVarP(&s.Workspace, "org", "o", "", "Alias of --workspace")
	cmd.Flags().StringVarP(&s.Env, "env", "e", "", "Use variables of this deployment environment")
}

// Resolve turns the flags into a Scope (repository by default).
func (s *ScopeFlags) Resolve(ctx context.Context, f *cmdutil.Factory) (*Scope, error) {
	if s.Workspace != "" && s.Env != "" {
		return nil, cmdutil.FlagErrorf("specify only one of `--workspace` or `--env`")
	}
	newClient := func(workspace string) (*bitbucket.Client, error) {
		httpClient, err := f.HttpClient(workspace)
		if err != nil {
			return nil, err
		}
		return bitbucket.NewClient(httpClient), nil
	}
	if s.Workspace != "" {
		client, err := newClient(s.Workspace)
		if err != nil {
			return nil, err
		}
		return &Scope{Path: bitbucket.WorkspaceVariables(s.Workspace), Label: "workspace " + s.Workspace, Client: client}, nil
	}
	repo, err := f.BaseRepo()
	if err != nil {
		return nil, err
	}
	client, err := newClient(repo.Workspace)
	if err != nil {
		return nil, err
	}
	if s.Env == "" {
		return &Scope{Path: bitbucket.RepoVariables(repo.Workspace, repo.Name), Label: repo.FullName(), Client: client}, nil
	}
	envs, err := client.Environments(ctx, repo.Workspace, repo.Name)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range envs {
		if e.UUID == s.Env || strings.EqualFold(e.Name, s.Env) {
			return &Scope{
				Path:   bitbucket.DeploymentVariables(repo.Workspace, repo.Name, e.UUID),
				Label:  fmt.Sprintf("%s environment %s", repo.FullName(), e.Name),
				Client: client,
			}, nil
		}
		names = append(names, e.Name)
	}
	return nil, fmt.Errorf("no deployment environment %q in %s; environments: %s", s.Env, repo.FullName(), strings.Join(names, ", "))
}

// Find returns the variable with key, or nil.
func Find(vars []bitbucket.PipelineVariable, key string) *bitbucket.PipelineVariable {
	for i := range vars {
		if vars[i].Key == key {
			return &vars[i]
		}
	}
	return nil
}

// ParseEnvFile reads KEY=VALUE lines, skipping blanks and # comments and unquoting values.
func ParseEnvFile(r io.Reader) ([][2]string, error) {
	var out [][2]string
	sc := bufio.NewScanner(r)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		k, v, ok := strings.Cut(line, "=")
		if !ok || strings.TrimSpace(k) == "" {
			return nil, fmt.Errorf("line %d: expected KEY=VALUE", n)
		}
		v = strings.TrimSpace(v)
		if len(v) >= 2 && (v[0] == '"' && v[len(v)-1] == '"' || v[0] == '\'' && v[len(v)-1] == '\'') {
			v = v[1 : len(v)-1]
		}
		out = append(out, [2]string{strings.TrimSpace(k), v})
	}
	return out, sc.Err()
}

// Values returns the name/value pairs to set, from --env-file, --body, stdin or a prompt
// (hidden for secrets).
func Values(f *cmdutil.Factory, args []string, body string, bodySet bool, envFile string, secret bool) ([][2]string, error) {
	if envFile != "" {
		file, err := os.Open(envFile)
		if err != nil {
			return nil, err
		}
		defer func() { _ = file.Close() }()
		return ParseEnvFile(file)
	}
	value := body
	switch {
	case bodySet:
	case f.IOStreams.CanPrompt() && secret:
		v, err := f.Prompter.Password("Paste your secret:")
		if err != nil {
			return nil, err
		}
		value = v
	case f.IOStreams.CanPrompt():
		v, err := f.Prompter.Input("Paste your variable:", "")
		if err != nil {
			return nil, err
		}
		value = v
	default:
		b, err := io.ReadAll(f.IOStreams.In)
		if err != nil {
			return nil, err
		}
		value = strings.TrimRight(string(b), "\r\n")
	}
	return [][2]string{{args[0], value}}, nil
}

// Export is a variable for --json.
type Export struct{ bitbucket.PipelineVariable }

func (v Export) ExportData(fields []string) map[string]any {
	data := map[string]any{}
	for _, f := range fields {
		switch f {
		case "name":
			data[f] = v.Key
		case "value":
			data[f] = v.Value
		}
	}
	return data
}

// Bitbucket's variable list lags a few seconds behind writes, so a lookup that misses
// is retried before giving up. Tests set LookupDelay to 0.
var (
	LookupDelay    = 2 * time.Second
	lookupAttempts = 4
)

// Lookup finds key in the scope's variables, retrying while the list catches up.
func (s *Scope) Lookup(ctx context.Context, key string) (*bitbucket.PipelineVariable, error) {
	for attempt := 1; ; attempt++ {
		vars, err := s.Client.ListVariables(ctx, s.Path)
		if err != nil {
			return nil, err
		}
		if v := Find(vars, key); v != nil || attempt == lookupAttempts {
			return v, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(LookupDelay):
		}
	}
}

// Set creates key, or updates it when Bitbucket says it already exists (409). Creating
// first avoids relying on the lagging list. check sees the existing variable before an
// update and can refuse it; Set reports whether the variable existed.
func (s *Scope) Set(ctx context.Context, key, value string, secured bool, check func(existing *bitbucket.PipelineVariable) error) (bool, error) {
	err := s.Client.CreateVariable(ctx, s.Path, key, value, secured)
	var httpErr *bitbucket.HTTPError
	if err == nil || !errors.As(err, &httpErr) || httpErr.StatusCode != http.StatusConflict {
		return false, err
	}
	v, err := s.Lookup(ctx, key)
	if err != nil {
		return true, err
	}
	if v == nil {
		return true, fmt.Errorf("%s already exists in %s, but Bitbucket didn't list it; try again in a few seconds", key, s.Label)
	}
	if check != nil {
		if err := check(v); err != nil {
			return true, err
		}
	}
	return true, s.Client.UpdateVariable(ctx, s.Path, v.UUID, key, value, secured)
}
