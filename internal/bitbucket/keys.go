package bitbucket

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type SSHKey struct {
	UUID      string     `json:"uuid"`
	Label     string     `json:"label"`
	Key       string     `json:"key"`
	Comment   string     `json:"comment"`
	CreatedOn time.Time  `json:"created_on"`
	LastUsed  *time.Time `json:"last_used"`
}

type GPGKey struct {
	KeyID       string     `json:"key_id"`
	Fingerprint string     `json:"fingerprint"`
	Name        string     `json:"name"`
	AddedOn     time.Time  `json:"added_on"`
	ExpiresOn   *time.Time `json:"expires_on"`
	LastUsed    *time.Time `json:"last_used"`
}

func userPath(userUUID string) string { return "users/" + url.PathEscape(userUUID) }

func listAll[T any](ctx context.Context, c *Client, path string) ([]T, error) {
	var out []T
	err := c.Paginate(ctx, path, func(values json.RawMessage) (bool, error) {
		var page []T
		if err := json.Unmarshal(values, &page); err != nil {
			return false, err
		}
		out = append(out, page...)
		return true, nil
	})
	return out, err
}

func (c *Client) ListSSHKeys(ctx context.Context, userUUID string) ([]SSHKey, error) {
	return listAll[SSHKey](ctx, c, userPath(userUUID)+"/ssh-keys?pagelen=100")
}

func (c *Client) AddSSHKey(ctx context.Context, userUUID, key, label string) (*SSHKey, error) {
	var k SSHKey
	body := map[string]any{"key": key}
	if label != "" {
		body["label"] = label
	}
	_, _, err := c.send(ctx, http.MethodPost, userPath(userUUID)+"/ssh-keys", body, &k)
	return &k, err
}

func (c *Client) DeleteSSHKey(ctx context.Context, userUUID, keyUUID string) error {
	_, _, err := c.send(ctx, http.MethodDelete, userPath(userUUID)+"/ssh-keys/"+url.PathEscape(keyUUID), nil, nil)
	return err
}

func (c *Client) ListGPGKeys(ctx context.Context, userUUID string) ([]GPGKey, error) {
	return listAll[GPGKey](ctx, c, userPath(userUUID)+"/gpg-keys?pagelen=100")
}

func (c *Client) AddGPGKey(ctx context.Context, userUUID, key string) (*GPGKey, error) {
	var k GPGKey
	_, _, err := c.send(ctx, http.MethodPost, userPath(userUUID)+"/gpg-keys", map[string]any{"key": key}, &k)
	return &k, err
}

func (c *Client) DeleteGPGKey(ctx context.Context, userUUID, fingerprint string) error {
	_, _, err := c.send(ctx, http.MethodDelete, userPath(userUUID)+"/gpg-keys/"+url.PathEscape(fingerprint), nil, nil)
	return err
}

// DeployKey is a repository's read-only SSH access key.
type DeployKey struct {
	ID       int        `json:"id"`
	Key      string     `json:"key"`
	Label    string     `json:"label"`
	Comment  string     `json:"comment"`
	AddedOn  time.Time  `json:"added_on"`
	LastUsed *time.Time `json:"last_used"`
}

func (c *Client) ListDeployKeys(ctx context.Context, workspace, slug string) ([]DeployKey, error) {
	return listAll[DeployKey](ctx, c, repoPath(workspace, slug)+"/deploy-keys?pagelen=100")
}

func (c *Client) AddDeployKey(ctx context.Context, workspace, slug, key, label string) (*DeployKey, error) {
	var k DeployKey
	body := map[string]any{"key": key}
	if label != "" {
		body["label"] = label
	}
	_, _, err := c.send(ctx, http.MethodPost, repoPath(workspace, slug)+"/deploy-keys", body, &k)
	return &k, err
}

func (c *Client) DeleteDeployKey(ctx context.Context, workspace, slug string, id int) error {
	_, _, err := c.send(ctx, http.MethodDelete, fmt.Sprintf("%s/deploy-keys/%d", repoPath(workspace, slug), id), nil, nil)
	return err
}
