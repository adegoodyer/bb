package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// All data is invented. Times are relative to now so "about 2 hours ago"
// stays true whenever the demo is recorded.

const repo = "example/app"

var (
	now = time.Now().UTC()
	ago = func(d time.Duration) string { return now.Add(-d).Format(time.RFC3339) }
)

type user struct{ nick, name string }

var (
	sam   = user{"sam", "Sam Rivera"}
	alex  = user{"alex", "Alex Chen"}
	priya = user{"priya", "Priya Patel"}
	jo    = user{"jo", "Jo Becker"}
)

func account(u user) map[string]any {
	return map[string]any{
		"uuid": "{" + u.nick + "}", "account_id": u.nick, "nickname": u.nick, "display_name": u.name,
	}
}

type pr struct {
	id              int
	title, branch   string
	author          user
	age             time.Duration
	draft           bool
	description     string
	reviewers       []user
	approvedBy      []user
	comments, tasks int
}

var prs = []pr{
	{id: 12, title: "Retry webhook deliveries with backoff", branch: "webhook-retries", author: alex, age: 2 * time.Hour,
		description: "Failed webhook deliveries are now retried up to 5 times with exponential backoff.\n\n- Adds `retry.Policy` with jitter\n- Records each attempt in the delivery log\n- Closes #41",
		reviewers:   []user{sam, priya}, approvedBy: []user{priya}, comments: 3, tasks: 1},
	{id: 11, title: "Add dark mode to the dashboard", branch: "dark-mode", author: priya, age: 26 * time.Hour,
		reviewers: []user{alex}, comments: 5},
	{id: 10, title: "Upgrade to Postgres 18", branch: "postgres-18", author: jo, age: 3 * 24 * time.Hour, draft: true},
	{id: 9, title: "Cache feature flags for 30 seconds", branch: "flag-cache", author: sam, age: 5 * 24 * time.Hour,
		reviewers: []user{jo}, approvedBy: []user{jo}, comments: 1},
}

func (p pr) hasReviewer(u user) bool {
	for _, r := range p.reviewers {
		if r == u {
			return true
		}
	}
	return false
}

func (p pr) json() map[string]any {
	var reviewers []map[string]any
	var participants []map[string]any
	for _, r := range p.reviewers {
		reviewers = append(reviewers, account(r))
		approved := false
		for _, a := range p.approvedBy {
			approved = approved || a == r
		}
		state := any(nil)
		if approved {
			state = "approved"
		}
		participants = append(participants, map[string]any{"user": account(r), "role": "REVIEWER", "approved": approved, "state": state})
	}
	return map[string]any{
		"id": p.id, "title": p.title, "description": p.description, "state": "OPEN", "draft": p.draft,
		"created_on": ago(p.age), "updated_on": ago(p.age / 2),
		"comment_count": p.comments, "task_count": p.tasks,
		"author": account(p.author),
		"source": map[string]any{
			"branch":     map[string]any{"name": p.branch},
			"commit":     map[string]any{"hash": fmt.Sprintf("%07x", 0xa1b2c3d+p.id)},
			"repository": map[string]any{"full_name": repo, "uuid": "{app}"},
		},
		"destination": map[string]any{
			"branch":     map[string]any{"name": "main"},
			"commit":     map[string]any{"hash": "9f8e7d6"},
			"repository": map[string]any{"full_name": repo, "uuid": "{app}"},
		},
		"reviewers": reviewers, "participants": participants,
		"links": map[string]any{"html": map[string]any{"href": fmt.Sprintf("https://bitbucket.org/%s/pull-requests/%d", repo, p.id)}},
	}
}

type check struct {
	name, state, description string
	started, took            time.Duration
	build                    int
}

var checks = []check{
	{"Unit tests", "SUCCESSFUL", "212 passed", 50 * time.Minute, 3*time.Minute + 10*time.Second, 88},
	{"Lint", "SUCCESSFUL", "", 50 * time.Minute, 48 * time.Second, 88},
	{"Integration tests", "FAILED", "1 failed: TestWebhookTimeout", 50 * time.Minute, 6*time.Minute + 2*time.Second, 88},
	{"Deploy preview", "INPROGRESS", "Deploying to preview-12", 2 * time.Minute, 0, 89},
}

// statuses gives PR 12 a mix of results; the others pass or have no builds.
func statuses(id int) []map[string]any {
	list := checks
	switch id {
	case 10:
		list = nil
	case 11, 9:
		list = []check{checks[0], checks[1]}
	}
	out := []map[string]any{}
	for _, c := range list {
		updated := now.Add(-c.started + c.took)
		if c.took == 0 {
			updated = now
		}
		out = append(out, map[string]any{
			"state": c.state, "key": strings.ToLower(strings.ReplaceAll(c.name, " ", "-")), "name": c.name,
			"url":         fmt.Sprintf("https://bitbucket.org/%s/pipelines/results/%d", repo, c.build),
			"description": c.description, "created_on": ago(c.started), "updated_on": updated.Format(time.RFC3339),
		})
	}
	return out
}

type run struct {
	build          int
	branch, result string // result "" = in progress
	trigger        string
	by             user
	age, took      time.Duration
	custom         string
}

var runs = []run{
	{89, "webhook-retries", "", "PUSH", alex, 2 * time.Minute, 0, ""},
	{88, "webhook-retries", "FAILED", "PUSH", alex, 50 * time.Minute, 6*time.Minute + 2*time.Second, ""},
	{87, "main", "SUCCESSFUL", "MANUAL", sam, 3 * time.Hour, 4*time.Minute + 31*time.Second, "deploy"},
	{86, "dark-mode", "SUCCESSFUL", "PUSH", priya, 26 * time.Hour, 5*time.Minute + 12*time.Second, ""},
	{85, "main", "SUCCESSFUL", "PUSH", jo, 2 * 24 * time.Hour, 4*time.Minute + 58*time.Second, ""},
}

func (r run) json() map[string]any {
	state := map[string]any{"name": "IN_PROGRESS", "stage": map[string]any{"name": "RUNNING"}}
	var completed any
	if r.result != "" {
		state = map[string]any{"name": "COMPLETED", "result": map[string]any{"name": r.result}}
		completed = ago(r.age - r.took)
	}
	selector := map[string]any{"type": "branches", "pattern": r.branch}
	if r.custom != "" {
		selector = map[string]any{"type": "custom", "pattern": r.custom}
	}
	duration := int(r.took.Seconds())
	if r.result == "" {
		duration = int(r.age.Seconds())
	}
	return map[string]any{
		"uuid": fmt.Sprintf("{run-%d}", r.build), "build_number": r.build, "creator": account(r.by),
		"target": map[string]any{
			"type": "pipeline_ref_target", "ref_type": "branch", "ref_name": r.branch, "selector": selector,
			"commit": map[string]any{"hash": fmt.Sprintf("%07x", 0xc0ffee0+r.build)},
		},
		"trigger": map[string]any{"name": r.trigger}, "state": state,
		"created_on": ago(r.age), "completed_on": completed, "duration_in_seconds": duration,
	}
}

func page(values any, size int) map[string]any {
	return map[string]any{"values": values, "size": size, "page": 1, "pagelen": 30}
}

func respond(r *http.Request) ([]byte, bool) {
	path := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/2.0/"), "/")
	base := "repositories/" + repo
	var v any
	switch {
	case path == "user":
		v = account(alex)
	case path == base+"/pullrequests":
		// The demo user is alex: author of #12, reviewer of #11.
		q := r.URL.Query().Get("q")
		list := []map[string]any{}
		for _, p := range prs {
			switch {
			case strings.Contains(q, "author.uuid") && p.author != alex:
			case strings.Contains(q, "reviewers.uuid") && !p.hasReviewer(alex):
			default:
				list = append(list, p.json())
			}
		}
		v = page(list, len(list))
	case strings.HasPrefix(path, base+"/pullrequests/"):
		rest := strings.TrimPrefix(path, base+"/pullrequests/")
		id, sub, _ := strings.Cut(rest, "/")
		var found *pr
		for i := range prs {
			if fmt.Sprint(prs[i].id) == id {
				found = &prs[i]
			}
		}
		if found == nil {
			return nil, false
		}
		switch sub {
		case "":
			v = found.json()
		case "statuses":
			s := statuses(found.id)
			v = page(s, len(s))
		case "diffstat":
			v = page([]map[string]any{
				{"status": "modified", "lines_added": 84, "lines_removed": 12, "new": map[string]any{"path": "internal/webhook/deliver.go"}},
				{"status": "added", "lines_added": 61, "lines_removed": 0, "new": map[string]any{"path": "internal/retry/policy.go"}},
			}, 2)
		case "comments":
			v = page([]any{}, 0)
		default:
			return nil, false
		}
	case path == base+"/pipelines":
		var list []map[string]any
		for _, run := range runs {
			list = append(list, run.json())
		}
		v = page(list, 89)
	default:
		return nil, false
	}
	b, err := json.Marshal(v)
	return b, err == nil
}
