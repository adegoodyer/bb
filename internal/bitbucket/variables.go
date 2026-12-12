package bitbucket

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"time"
)

type PipelineVariable struct {
	UUID    string `json:"uuid"`
	Key     string `json:"key"`
	Value   string `json:"value"`
	Secured bool   `json:"secured"`
}

// VariablesPath is the collection URL for repository, workspace or deployment variables.
type VariablesPath string

func RepoVariables(workspace, slug string) VariablesPath {
	return VariablesPath(repoPath(workspace, slug) + "/pipelines_config/variables")
}

func WorkspaceVariables(workspace string) VariablesPath {
	return VariablesPath("workspaces/" + url.PathEscape(workspace) + "/pipelines-config/variables")
}

func DeploymentVariables(workspace, slug, envUUID string) VariablesPath {
	return VariablesPath(repoPath(workspace, slug) + "/deployments_config/environments/" + url.PathEscape(envUUID) + "/variables")
}

func (c *Client) ListVariables(ctx context.Context, path VariablesPath) ([]PipelineVariable, error) {
	var out []PipelineVariable
	err := c.Paginate(ctx, string(path)+"?pagelen=100", func(values json.RawMessage) (bool, error) {
		var page []PipelineVariable
		if err := json.Unmarshal(values, &page); err != nil {
			return false, err
		}
		out = append(out, page...)
		return true, nil
	})
	return out, err
}

func (c *Client) CreateVariable(ctx context.Context, path VariablesPath, key, value string, secured bool) error {
	_, _, err := c.send(ctx, http.MethodPost, string(path), map[string]any{"key": key, "value": value, "secured": secured}, nil)
	return err
}

func (c *Client) UpdateVariable(ctx context.Context, path VariablesPath, uuid, key, value string, secured bool) error {
	_, _, err := c.send(ctx, http.MethodPut, string(path)+"/"+url.PathEscape(uuid), map[string]any{"key": key, "value": value, "secured": secured}, nil)
	return err
}

func (c *Client) DeleteVariable(ctx context.Context, path VariablesPath, uuid string) error {
	_, _, err := c.send(ctx, http.MethodDelete, string(path)+"/"+url.PathEscape(uuid), nil, nil)
	return err
}

type Environment struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}

func (c *Client) Environments(ctx context.Context, workspace, slug string) ([]Environment, error) {
	var out []Environment
	err := c.Paginate(ctx, repoPath(workspace, slug)+"/environments?pagelen=100", func(values json.RawMessage) (bool, error) {
		var page []Environment
		if err := json.Unmarshal(values, &page); err != nil {
			return false, err
		}
		out = append(out, page...)
		return true, nil
	})
	return out, err
}

type PipelineCache struct {
	UUID          string    `json:"uuid"`
	Name          string    `json:"name"`
	Path          string    `json:"path"`
	FileSizeBytes int64     `json:"file_size_bytes"`
	CreatedOn     time.Time `json:"created_on"`
}

func cachesPath(workspace, slug string) string {
	return repoPath(workspace, slug) + "/pipelines-config/caches"
}

func (c *Client) ListCaches(ctx context.Context, workspace, slug string) ([]PipelineCache, error) {
	var out []PipelineCache
	err := c.Paginate(ctx, cachesPath(workspace, slug)+"?pagelen=100", func(values json.RawMessage) (bool, error) {
		var page []PipelineCache
		if err := json.Unmarshal(values, &page); err != nil {
			return false, err
		}
		out = append(out, page...)
		return true, nil
	})
	return out, err
}

// DeleteCachesByName deletes every version of the named cache.
func (c *Client) DeleteCachesByName(ctx context.Context, workspace, slug, name string) error {
	_, _, err := c.send(ctx, http.MethodDelete, cachesPath(workspace, slug)+"?"+url.Values{"name": {name}}.Encode(), nil, nil)
	return err
}

func (c *Client) DeleteCache(ctx context.Context, workspace, slug, uuid string) error {
	_, _, err := c.send(ctx, http.MethodDelete, cachesPath(workspace, slug)+"/"+url.PathEscape(uuid), nil, nil)
	return err
}
