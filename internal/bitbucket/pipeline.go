package bitbucket

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type PipelineSelector struct {
	Type    string `json:"type"`
	Pattern string `json:"pattern,omitempty"`
}

type Pipeline struct {
	UUID        string  `json:"uuid"`
	BuildNumber int     `json:"build_number"`
	Creator     Account `json:"creator"`
	Target      struct {
		Type     string           `json:"type"`
		RefType  string           `json:"ref_type"`
		RefName  string           `json:"ref_name"`
		Selector PipelineSelector `json:"selector"`
		Commit   *struct {
			Hash string `json:"hash"`
		} `json:"commit"`
		Source      string `json:"source"` // pull request targets
		Destination string `json:"destination"`
	} `json:"target"`
	Trigger struct {
		Name string `json:"name"`
	} `json:"trigger"`
	State struct {
		Name   string `json:"name"` // PENDING, IN_PROGRESS, COMPLETED
		Result *struct {
			Name string `json:"name"` // SUCCESSFUL, FAILED, ERROR, STOPPED, EXPIRED
		} `json:"result"`
		Stage *struct {
			Name string `json:"name"` // RUNNING, PAUSED
		} `json:"stage"`
	} `json:"state"`
	CreatedOn         time.Time  `json:"created_on"`
	CompletedOn       *time.Time `json:"completed_on"`
	DurationInSeconds int        `json:"duration_in_seconds"`

	// Steps is filled only when a command needs it.
	Steps []PipelineStep `json:"-"`
	// RawTarget is the target exactly as Bitbucket returned it, for reruns.
	RawTarget json.RawMessage `json:"-"`
}

func (p *Pipeline) UnmarshalJSON(b []byte) error {
	type plain Pipeline
	if err := json.Unmarshal(b, (*plain)(p)); err != nil {
		return err
	}
	var raw struct {
		Target json.RawMessage `json:"target"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	p.RawTarget = raw.Target
	return nil
}

type PipelineStep struct {
	UUID  string `json:"uuid"`
	Name  string `json:"name"`
	State struct {
		Name   string `json:"name"`
		Result *struct {
			Name string `json:"name"`
		} `json:"result"`
	} `json:"state"`
	StartedOn         *time.Time `json:"started_on"`
	CompletedOn       *time.Time `json:"completed_on"`
	DurationInSeconds int        `json:"duration_in_seconds"`
}

// Name is gh's "workflow name": the pipeline definition that ran.
func (p *Pipeline) Name() string {
	sel := p.Target.Selector
	switch sel.Type {
	case "", "default":
		if p.Target.Type == "pipeline_pullrequest_target" {
			return "pull-requests"
		}
		return "default"
	}
	return sel.Type + ": " + sel.Pattern
}

// Branch is the branch (or tag) the pipeline ran on.
func (p *Pipeline) Branch() string {
	if p.Target.RefName != "" {
		return p.Target.RefName
	}
	return p.Target.Source
}

// Event is gh's event: the trigger, lower-case.
func (p *Pipeline) Event() string { return strings.ToLower(p.Trigger.Name) }

// GHStatus maps Bitbucket's state onto gh's status and conclusion.
func (p *Pipeline) GHStatus() (status, conclusion string) {
	return ghStatus(p.State.Name, resultName(p.State.Result))
}

func (s *PipelineStep) GHStatus() (status, conclusion string) {
	return ghStatus(s.State.Name, resultName(s.State.Result))
}

func resultName(r *struct {
	Name string `json:"name"`
}) string {
	if r == nil {
		return ""
	}
	return r.Name
}

func ghStatus(state, result string) (string, string) {
	switch state {
	case "PENDING", "PARSING":
		return "queued", ""
	case "IN_PROGRESS":
		return "in_progress", ""
	case "COMPLETED":
		switch result {
		case "SUCCESSFUL":
			return "completed", "success"
		case "STOPPED":
			return "completed", "cancelled"
		case "EXPIRED":
			return "completed", "stale"
		case "NOT_RUN":
			return "completed", "skipped"
		}
		return "completed", "failure"
	}
	return strings.ToLower(state), ""
}

// Elapsed is the run's duration, or the time since it started if still running.
func (p *Pipeline) Elapsed(now time.Time) time.Duration {
	if p.CompletedOn != nil {
		return p.CompletedOn.Sub(p.CreatedOn).Round(time.Second)
	}
	if p.DurationInSeconds > 0 && p.State.Name == "COMPLETED" {
		return time.Duration(p.DurationInSeconds) * time.Second
	}
	return now.Sub(p.CreatedOn).Round(time.Second)
}

func pipelinesPath(workspace, slug string) string {
	return repoPath(workspace, slug) + "/pipelines"
}

// RunURL is the run's page on bitbucket.org.
func RunURL(workspace, slug string, buildNumber int) string {
	return fmt.Sprintf("https://bitbucket.org/%s/%s/pipelines/results/%d", workspace, slug, buildNumber)
}

// ListPipelines lists runs newest first; query holds Bitbucket's filter parameters.
// For what Bitbucket can't filter by, keep reports whether to include a run, and
// whether any older one could be included, so that the rest aren't fetched.
func (c *Client) ListPipelines(ctx context.Context, workspace, slug string, query url.Values, limit int, keep func(*Pipeline) (ok, more bool)) ([]Pipeline, error) {
	q := url.Values{}
	for k, v := range query {
		q[k] = v
	}
	q.Set("sort", "-created_on")
	pagelen := min(limit, 100)
	if keep != nil {
		pagelen = 100
	}
	q.Set("pagelen", strconv.Itoa(pagelen))
	next := pipelinesPath(workspace, slug) + "/?" + q.Encode()
	var out []Pipeline
	for next != "" && len(out) < limit {
		var page struct {
			Values []Pipeline `json:"values"`
			Next   string     `json:"next"`
		}
		if err := c.REST(ctx, http.MethodGet, next, nil, &page); err != nil {
			return nil, err
		}
		next = page.Next
		for i := range page.Values {
			ok, more := true, true
			if keep != nil {
				ok, more = keep(&page.Values[i])
			}
			if ok {
				out = append(out, page.Values[i])
			}
			if !more {
				next = ""
				break
			}
		}
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// ErrRunNotFound means no pipeline matched the given number or UUID.
var ErrRunNotFound = errors.New("run not found")

// GetPipeline accepts a build number or a {uuid}. The API documents only UUIDs, so a
// build number is tried directly and then looked up among recent runs.
func (c *Client) GetPipeline(ctx context.Context, workspace, slug, id string) (*Pipeline, error) {
	var p Pipeline
	err := c.REST(ctx, http.MethodGet, pipelinesPath(workspace, slug)+"/"+url.PathEscape(id), nil, &p)
	if err == nil {
		return &p, nil
	}
	if !isNotFound(err) {
		return nil, err
	}
	n, convErr := strconv.Atoi(id)
	if convErr != nil {
		return nil, ErrRunNotFound
	}
	found, err := c.ListPipelines(ctx, workspace, slug, nil, 1, func(p *Pipeline) (ok, more bool) {
		return p.BuildNumber == n, p.BuildNumber > n
	})
	if err != nil {
		return nil, err
	}
	if len(found) == 0 {
		return nil, ErrRunNotFound
	}
	return &found[0], nil
}

func isNotFound(err error) bool {
	var httpErr *HTTPError
	return errors.As(err, &httpErr) && httpErr.StatusCode == http.StatusNotFound
}

func (c *Client) PipelineSteps(ctx context.Context, workspace, slug, pipelineUUID string) ([]PipelineStep, error) {
	var out []PipelineStep
	err := c.Paginate(ctx, pipelinesPath(workspace, slug)+"/"+url.PathEscape(pipelineUUID)+"/steps/?pagelen=100", func(values json.RawMessage) (bool, error) {
		var page []PipelineStep
		if err := json.Unmarshal(values, &page); err != nil {
			return false, err
		}
		out = append(out, page...)
		return true, nil
	})
	return out, err
}

func (c *Client) StepLog(ctx context.Context, workspace, slug, pipelineUUID, stepUUID string) ([]byte, error) {
	return c.Raw(ctx, fmt.Sprintf("%s/%s/steps/%s/log", pipelinesPath(workspace, slug), url.PathEscape(pipelineUUID), url.PathEscape(stepUUID)))
}

// TriggerPipeline starts a run from body (Bitbucket's shape: target and variables).
func (c *Client) TriggerPipeline(ctx context.Context, workspace, slug string, body map[string]any) (*Pipeline, error) {
	var p Pipeline
	_, _, err := c.send(ctx, http.MethodPost, pipelinesPath(workspace, slug)+"/", body, &p)
	return &p, err
}

func (c *Client) StopPipeline(ctx context.Context, workspace, slug, pipelineUUID string) error {
	_, _, err := c.send(ctx, http.MethodPost, pipelinesPath(workspace, slug)+"/"+url.PathEscape(pipelineUUID)+"/stopPipeline", nil, nil)
	return err
}
