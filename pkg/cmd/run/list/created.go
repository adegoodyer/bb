package list

import (
	"fmt"
	"strings"
	"time"
)

// dateRange is from start up to, but not including, end; a zero time is open-ended.
type dateRange struct{ start, end time.Time }

func (r dateRange) contains(t time.Time) bool {
	return !r.before(t) && (r.end.IsZero() || t.Before(r.end))
}

// before reports whether t is earlier than the whole range.
func (r dateRange) before(t time.Time) bool { return !r.start.IsZero() && t.Before(r.start) }

// parseCreated reads GitHub's date syntax, which gh's --created takes: a date or
// time, one after >, >=, < or <=, or two joined by "..", either of which can be "*".
func parseCreated(s string) (dateRange, error) {
	if from, to, ok := strings.Cut(s, ".."); ok {
		var r, last dateRange
		var err error
		if from != "*" {
			if r, err = parseMoment(from); err != nil {
				return dateRange{}, err
			}
		}
		if to != "*" {
			if last, err = parseMoment(to); err != nil {
				return dateRange{}, err
			}
		}
		r.end = last.end
		if !r.end.IsZero() && !r.start.Before(r.end) {
			return dateRange{}, fmt.Errorf("%s ends before it starts", s)
		}
		return r, nil
	}
	value := strings.TrimLeft(s, "<>=")
	m, err := parseMoment(strings.TrimSpace(value))
	if err != nil {
		return dateRange{}, err
	}
	switch op := s[:len(s)-len(value)]; op {
	case "":
		return m, nil
	case ">":
		return dateRange{start: m.end}, nil
	case ">=":
		return dateRange{start: m.start}, nil
	case "<":
		return dateRange{end: m.start}, nil
	case "<=":
		return dateRange{end: m.end}, nil
	default:
		return dateRange{}, fmt.Errorf("unknown comparison %q", op)
	}
}

// parseMoment returns the day (in UTC, as on GitHub) or the second that s names.
func parseMoment(s string) (dateRange, error) {
	if t, err := time.Parse(time.DateOnly, s); err == nil {
		return dateRange{t, t.AddDate(0, 0, 1)}, nil
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return dateRange{t, t.Add(time.Second)}, nil
	}
	return dateRange{}, fmt.Errorf("%q isn't a date like 2026-12-01 or 2026-12-01T10:00:00Z", s)
}
