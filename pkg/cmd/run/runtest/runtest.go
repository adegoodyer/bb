// Package runtest builds pipeline fixtures for run and workflow command tests.
package runtest

import (
	"encoding/json"
	"time"
)

// Run is a Bitbucket pipeline JSON object; state is e.g. "COMPLETED/SUCCESSFUL" or "IN_PROGRESS".
func Run(number int, selector, branch, trigger, state string, created time.Time, durationSec int) map[string]any {
	selType, pattern, _ := cut(selector, ":")
	st := map[string]any{}
	name, result, hasResult := cut(state, "/")
	st["name"] = name
	if hasResult {
		st["result"] = map[string]any{"name": result}
	}
	p := map[string]any{
		"uuid": "{run-" + itoa(number) + "}", "build_number": number,
		"creator": map[string]any{"nickname": "monalisa"},
		"target": map[string]any{
			"type": "pipeline_ref_target", "ref_type": "branch", "ref_name": branch,
			"selector": map[string]any{"type": selType, "pattern": pattern},
			"commit":   map[string]any{"hash": "abc123def456"},
		},
		"trigger":    map[string]any{"name": trigger},
		"state":      st,
		"created_on": created.Format(time.RFC3339Nano),
	}
	if name == "COMPLETED" {
		p["completed_on"] = created.Add(time.Duration(durationSec) * time.Second).Format(time.RFC3339Nano)
		p["duration_in_seconds"] = durationSec
	}
	return p
}

// Step is a pipeline step JSON object.
func Step(uuid, name, state string, durationSec int) map[string]any {
	n, result, has := cut(state, "/")
	st := map[string]any{"name": n}
	if has {
		st["result"] = map[string]any{"name": result}
	}
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	s := map[string]any{"uuid": uuid, "name": name, "state": st, "started_on": start.Format(time.RFC3339)}
	if n == "COMPLETED" {
		s["completed_on"] = start.Add(time.Duration(durationSec) * time.Second).Format(time.RFC3339)
		s["duration_in_seconds"] = durationSec
	}
	return s
}

func Page(values ...map[string]any) string {
	b, _ := json.Marshal(map[string]any{"values": values})
	return string(b)
}

func JSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func cut(s, sep string) (string, string, bool) {
	for i := 0; i+len(sep) <= len(s); i++ {
		if s[i:i+len(sep)] == sep {
			return s[:i], s[i+len(sep):], true
		}
	}
	return s, "", false
}

func itoa(i int) string { b, _ := json.Marshal(i); return string(b) }
