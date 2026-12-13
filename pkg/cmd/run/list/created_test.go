package list

import (
	"testing"
	"time"
)

func TestParseCreated(t *testing.T) {
	// Each range is checked against times either side of its ends.
	tests := []struct {
		arg     string
		in, out []string
	}{
		{"2026-12-01", []string{"2026-12-01T00:00:00Z", "2026-12-01T23:59:59.9Z"}, []string{"2026-11-30T23:59:59.9Z", "2026-12-02T00:00:00Z"}},
		{">2026-12-01", []string{"2026-12-02T00:00:00Z"}, []string{"2026-12-01T23:59:59.9Z"}},
		{">=2026-12-01", []string{"2026-12-01T00:00:00Z", "2030-01-01T00:00:00Z"}, []string{"2026-11-30T23:59:59.9Z"}},
		{"<2026-12-01", []string{"2026-11-30T23:59:59.9Z"}, []string{"2026-12-01T00:00:00Z"}},
		{"<=2026-12-01", []string{"2026-12-01T23:59:59.9Z", "2001-01-01T00:00:00Z"}, []string{"2026-12-02T00:00:00Z"}},
		{"2026-12-01..2026-12-03", []string{"2026-12-01T00:00:00Z", "2026-12-03T23:59:59.9Z"}, []string{"2026-11-30T23:59:59.9Z", "2026-12-04T00:00:00Z"}},
		{"2026-12-01..*", []string{"2026-12-01T00:00:00Z", "2030-01-01T00:00:00Z"}, []string{"2026-11-30T23:59:59.9Z"}},
		{"*..2026-12-01", []string{"2001-01-01T00:00:00Z", "2026-12-01T23:59:59.9Z"}, []string{"2026-12-02T00:00:00Z"}},
		{"2026-12-01T10:00:00Z", []string{"2026-12-01T10:00:00Z", "2026-12-01T10:00:00.9Z"}, []string{"2026-12-01T09:59:59.9Z", "2026-12-01T10:00:01Z"}},
		{">=2026-12-01T10:00:00+02:00", []string{"2026-12-01T08:00:00Z"}, []string{"2026-12-01T07:59:59.9Z"}},
		{"2026-12-01T10:00:00Z..2026-12-01T12:00:00Z", []string{"2026-12-01T11:00:00Z", "2026-12-01T12:00:00.9Z"}, []string{"2026-12-01T12:00:01Z"}},
	}
	for _, tt := range tests {
		t.Run(tt.arg, func(t *testing.T) {
			r, err := parseCreated(tt.arg)
			if err != nil {
				t.Fatal(err)
			}
			for want, times := range map[bool][]string{true: tt.in, false: tt.out} {
				for _, s := range times {
					at, err := time.Parse(time.RFC3339, s)
					if err != nil {
						t.Fatal(err)
					}
					if r.contains(at) != want {
						t.Errorf("contains(%s) = %v, want %v", s, !want, want)
					}
				}
			}
		})
	}
}

func TestParseCreatedErrors(t *testing.T) {
	for _, arg := range []string{"", "yesterday", "2026-13-01", "01/12/2026", ">", ">=*", "2026-12-01..", "..2026-12-01", "2026-12-01..nope", ">2026-12-01..2026-12-02", "*"} {
		if _, err := parseCreated(arg); err == nil {
			t.Errorf("parseCreated(%q) gave no error", arg)
		}
	}
	want := "2026-12-03..2026-12-01 ends before it starts"
	if _, err := parseCreated("2026-12-03..2026-12-01"); err == nil || err.Error() != want {
		t.Errorf("err = %v, want %s", err, want)
	}
}
