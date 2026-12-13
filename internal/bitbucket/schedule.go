package bitbucket

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"time"
)

// PipelineSchedule runs a pipeline on a branch at set times.
type PipelineSchedule struct {
	UUID        string         `json:"uuid"`
	Enabled     bool           `json:"enabled"`
	CronPattern string         `json:"cron_pattern"` // Quartz, in UTC
	Target      ScheduleTarget `json:"target"`
	CreatedOn   time.Time      `json:"created_on"`
	UpdatedOn   time.Time      `json:"updated_on"`
}

type ScheduleTarget struct {
	Type     string           `json:"type"`
	RefType  string           `json:"ref_type"`
	RefName  string           `json:"ref_name"`
	Selector PipelineSelector `json:"selector"`
}

// Name is the pipeline that runs, named as in bitbucket-pipelines.yml.
func (s *PipelineSchedule) Name() string {
	if s.Target.Selector.Type == "default" {
		return "default"
	}
	return s.Target.Selector.Type + ": " + s.Target.Selector.Pattern
}

func schedulesPath(workspace, slug string) string {
	return repoPath(workspace, slug) + "/pipelines_config/schedules"
}

func schedulePath(workspace, slug, uuid string) string {
	return schedulesPath(workspace, slug) + "/" + url.PathEscape(uuid)
}

func (c *Client) ListSchedules(ctx context.Context, workspace, slug string) ([]PipelineSchedule, error) {
	var out []PipelineSchedule
	err := c.Paginate(ctx, schedulesPath(workspace, slug)+"?pagelen=100", func(values json.RawMessage) (bool, error) {
		var page []PipelineSchedule
		if err := json.Unmarshal(values, &page); err != nil {
			return false, err
		}
		out = append(out, page...)
		return true, nil
	})
	return out, err
}

func (c *Client) GetSchedule(ctx context.Context, workspace, slug, uuid string) (*PipelineSchedule, error) {
	var s PipelineSchedule
	if err := c.REST(ctx, http.MethodGet, schedulePath(workspace, slug, uuid), nil, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// CreateSchedule adds a schedule. Bitbucket doesn't check that the pipeline or
// the branch exists.
func (c *Client) CreateSchedule(ctx context.Context, workspace, slug, cronPattern string, enabled bool, target ScheduleTarget) (*PipelineSchedule, error) {
	var s PipelineSchedule
	_, _, err := c.send(ctx, http.MethodPost, schedulesPath(workspace, slug),
		map[string]any{"cron_pattern": cronPattern, "enabled": enabled, "target": target}, &s)
	return &s, err
}

// EnableSchedule turns a schedule on or off: all that Bitbucket lets an update change.
func (c *Client) EnableSchedule(ctx context.Context, workspace, slug, uuid string, enabled bool) error {
	_, _, err := c.send(ctx, http.MethodPut, schedulePath(workspace, slug, uuid), map[string]any{"enabled": enabled}, nil)
	return err
}

func (c *Client) DeleteSchedule(ctx context.Context, workspace, slug, uuid string) error {
	_, _, err := c.send(ctx, http.MethodDelete, schedulePath(workspace, slug, uuid), nil, nil)
	return err
}
