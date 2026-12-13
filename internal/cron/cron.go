// Package cron converts between ordinary five-field cron and the Quartz
// expressions that Bitbucket's schedules use.
//
// Quartz adds seconds and a year, needs "?" for whichever of the two day fields
// isn't used, and counts weekdays from 1 for Sunday, where cron has 0.
package cron

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type field struct {
	name     string
	min, max int
	names    []string // names[i] means min+i
}

var fields = []field{
	{"minute", 0, 59, nil},
	{"hour", 0, 23, nil},
	{"day of month", 1, 31, nil},
	{"month", 1, 12, []string{"JAN", "FEB", "MAR", "APR", "MAY", "JUN", "JUL", "AUG", "SEP", "OCT", "NOV", "DEC"}},
	{"day of week", 0, 7, weekdays},
}

var weekdays = []string{"SUN", "MON", "TUE", "WED", "THU", "FRI", "SAT"}

// ToQuartz converts a five-field expression. One of six or seven fields is taken
// to be Quartz already, and returned as it is for Bitbucket to check.
func ToQuartz(expr string) (string, error) {
	f := strings.Fields(expr)
	if len(f) == 6 || len(f) == 7 {
		return strings.Join(f, " "), nil
	}
	if len(f) != 5 {
		return "", fmt.Errorf("expected 5 fields (minute, hour, day of month, month, day of week), got %d", len(f))
	}
	var days []int
	for i := range f {
		values, err := fields[i].parse(f[i])
		if err != nil {
			return "", err
		}
		days = values // the last field's
		f[i] = strings.ToUpper(f[i])
	}
	dom, dow := f[2], "?"
	if set := weekdaySet(days); !allDays(set) {
		if dom != "*" {
			return "", errors.New("Bitbucket can't combine a day of the month with a day of the week; create a schedule for each") //nolint:staticcheck // a name
		}
		dom, dow = "?", formatDays(set, func(d int) string { return weekdays[d] })
	}
	return strings.Join([]string{"0", f[0], f[1], dom, f[3], dow, "*"}, " "), nil
}

// FromQuartz is the five-field form of a Quartz expression, or the expression
// unchanged when it has none.
func FromQuartz(expr string) string {
	f := strings.Fields(expr)
	if len(f) == 6 {
		f = append(f, "*")
	}
	if len(f) != 7 || f[0] != "0" || f[6] != "*" || strings.ContainsAny(f[3], "LW") {
		return expr
	}
	dom, dow := f[3], f[5]
	if dom == "?" {
		dom = "*"
	}
	if dow == "?" || dow == "*" {
		return strings.Join([]string{f[1], f[2], dom, f[4], "*"}, " ")
	}
	var set [7]bool
	for _, item := range strings.Split(dow, ",") {
		from, to, isRange := strings.Cut(item, "-")
		if !isRange {
			to = from
		}
		a, okA := quartzDay(from)
		b, okB := quartzDay(to)
		if !okA || !okB {
			return expr
		}
		for d := a; ; d = (d + 1) % 7 { // Quartz allows FRI-MON
			set[d] = true
			if d == b {
				break
			}
		}
	}
	days := "*"
	if !allDays(set) {
		days = formatDays(set, strconv.Itoa)
	}
	return strings.Join([]string{f[1], f[2], dom, f[4], days}, " ")
}

// quartzDay is a Quartz weekday as cron numbers it, from 0 for Sunday.
func quartzDay(s string) (int, bool) {
	if i := slices.Index(weekdays, strings.ToUpper(s)); i >= 0 {
		return i, true
	}
	n, err := strconv.Atoi(s)
	return n - 1, err == nil && n >= 1 && n <= 7
}

// parse checks a field and returns the values it stands for.
func (f field) parse(s string) ([]int, error) {
	var out []int
	for _, item := range strings.Split(s, ",") {
		base, stepText, hasStep := strings.Cut(item, "/")
		step := 1
		if hasStep {
			n, err := strconv.Atoi(stepText)
			if err != nil || n < 1 || n > f.max {
				return nil, fmt.Errorf("invalid %s %q: the step must be from 1 to %d", f.name, item, f.max)
			}
			step = n
		}
		from, to := f.min, f.max
		if base != "*" {
			first, last, isRange := strings.Cut(base, "-")
			a, okA := f.value(first)
			b, okB := a, okA
			if isRange {
				b, okB = f.value(last)
			} else if hasStep { // "5/15" is every 15 from 5
				b = f.max
			}
			if !okA || !okB {
				return nil, fmt.Errorf("invalid %s %q: must be from %d to %d", f.name, item, f.min, f.max)
			}
			if a > b {
				return nil, fmt.Errorf("invalid %s %q: the range is backwards", f.name, item)
			}
			from, to = a, b
		}
		for v := from; v <= to; v += step {
			out = append(out, v)
		}
	}
	return out, nil
}

func (f field) value(s string) (int, bool) {
	if i := slices.Index(f.names, strings.ToUpper(s)); i >= 0 {
		return f.min + i, true
	}
	n, err := strconv.Atoi(s)
	return n, err == nil && n >= f.min && n <= f.max
}

func weekdaySet(days []int) (set [7]bool) {
	for _, d := range days {
		set[d%7] = true // 7 is Sunday too
	}
	return set
}

func allDays(set [7]bool) bool { return !slices.Contains(set[:], false) }

// formatDays lists the days in set, joining neighbours into ranges.
func formatDays(set [7]bool, name func(int) string) string {
	var out []string
	for d := 0; d < 7; d++ {
		if !set[d] {
			continue
		}
		first := d
		for d+1 < 7 && set[d+1] {
			d++
		}
		if first == d {
			out = append(out, name(d))
		} else {
			out = append(out, name(first)+"-"+name(d))
		}
	}
	return strings.Join(out, ",")
}
