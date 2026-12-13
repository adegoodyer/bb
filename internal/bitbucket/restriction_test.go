package bitbucket

import "testing"

func TestMatchBranchPattern(t *testing.T) {
	// Checked against Bitbucket by deleting protected branches.
	for _, tt := range []struct {
		pattern, branch string
		want            bool
	}{
		{"main", "main", true},
		{"main", "main2", false},
		{"main*", "Main2", false},
		{"a*c", "aXc", true},
		{"a*c", "a/b/c", true},
		{"a*c", "abd", false},
		{"release/*", "release/1.2", true},
		{"release/*", "release", false},
		{"v1.0", "v1x0", false},
		{"*", "anything/at/all", true},
		{"**", "x/y", true},
	} {
		if got := MatchBranchPattern(tt.pattern, tt.branch); got != tt.want {
			t.Errorf("MatchBranchPattern(%q, %q) = %v", tt.pattern, tt.branch, got)
		}
	}
}
