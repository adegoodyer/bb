package ruleset

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/cli/go-gh/v2/pkg/text"
)

// ruleset is the restrictions on one branch pattern or type, which is how
// Bitbucket's settings show them.
type ruleset struct {
	Name       string // "main", "release/*" or "type: feature"
	Pattern    string
	BranchType string
	Rules      []bitbucket.BranchRestriction
}

// kinds describes restrictions, in the order they're shown.
var kinds = []struct {
	name     string
	describe func(*bitbucket.BranchRestriction) string
}{
	{"push", func(r *bitbucket.BranchRestriction) string { return who(r) + " can push" }},
	{"restrict_merges", func(r *bitbucket.BranchRestriction) string { return who(r) + " can merge pull requests" }},
	{"force", fixed("History can't be rewritten (no force pushes)")},
	{"delete", fixed("The branch can't be deleted")},
	{"require_approvals_to_merge", func(r *bitbucket.BranchRestriction) string {
		return "Merge check: at least " + count(r, "approval")
	}},
	{"require_default_reviewer_approvals_to_merge", func(r *bitbucket.BranchRestriction) string {
		return "Merge check: at least " + count(r, "approval") + " from default reviewers"
	}},
	{"require_review_group_approvals_to_merge", fixed("Merge check: approvals from the required review groups")},
	{"require_no_changes_requested", fixed("Merge check: no changes requested")},
	{"require_tasks_to_be_completed", fixed("Merge check: all tasks resolved")},
	{"require_all_comments_resolved", fixed("Merge check: all comments resolved")},
	{"require_passing_builds_to_merge", func(r *bitbucket.BranchRestriction) string {
		return "Merge check: at least " + count(r, "successful build") + " and none failed or running"
	}},
	{"require_commits_behind", func(r *bitbucket.BranchRestriction) string {
		return "Merge check: at most " + count(r, "commit") + " behind the destination branch"
	}},
	{"require_all_dependencies_merged", fixed("Merge check: pull requests it depends on are merged")},
	{enforceChecks, fixed("Merge checks must pass before merging")},
	{"reset_pullrequest_approvals_on_change", fixed("New commits reset approvals")},
	{"smart_reset_pullrequest_approvals", fixed("New commits reset approvals if they change the diff")},
	{"reset_pullrequest_changes_requested_on_change", fixed("New commits reset requested changes")},
	{"allow_auto_merge_when_builds_pass", fixed("Pull requests can be merged automatically once builds pass")},
}

const enforceChecks = "enforce_merge_checks"

func fixed(s string) func(*bitbucket.BranchRestriction) string {
	return func(*bitbucket.BranchRestriction) string { return s }
}

// who names the people and groups that a push or merge restriction exempts.
func who(r *bitbucket.BranchRestriction) string {
	var names []string
	for _, u := range r.Users {
		names = append(names, cmp.Or(u.Nickname, u.DisplayName))
	}
	for _, g := range r.Groups {
		names = append(names, "the "+cmp.Or(g.Name, g.Slug)+" group")
	}
	switch n := len(names); n {
	case 0:
		return "Nobody"
	case 1:
		return "Only " + names[0]
	default:
		return "Only " + strings.Join(names[:n-1], ", ") + " and " + names[n-1]
	}
}

func count(r *bitbucket.BranchRestriction, thing string) string {
	n := 0
	if r.Value != nil {
		n = *r.Value
	}
	return text.Pluralize(n, thing)
}

func describe(r *bitbucket.BranchRestriction) string {
	for _, k := range kinds {
		if k.name == r.Kind {
			return k.describe(r)
		}
	}
	if r.Value != nil { // added to Bitbucket since
		return fmt.Sprintf("%s: %d", r.Kind, *r.Value)
	}
	return r.Kind
}

func order(r *bitbucket.BranchRestriction) int {
	for i, k := range kinds {
		if k.name == r.Kind {
			return i
		}
	}
	return len(kinds)
}

// onlyWarn reports whether there are merge checks that nothing enforces: people
// are warned, but can still merge.
func onlyWarn(rules []bitbucket.BranchRestriction) bool {
	checks := false
	for i := range rules {
		if rules[i].Kind == enforceChecks {
			return false
		}
		checks = checks || strings.HasPrefix(describe(&rules[i]), "Merge check: ")
	}
	return checks
}

// group gathers restrictions into rulesets: patterns by name, then branch types.
func group(all []bitbucket.BranchRestriction) []ruleset {
	var out []ruleset
	index := map[string]int{}
	for _, r := range all {
		set := ruleset{Name: r.Pattern, Pattern: r.Pattern}
		if r.BranchMatchKind == "branching_model" {
			set = ruleset{Name: "type: " + r.BranchType, BranchType: r.BranchType}
		}
		i, ok := index[set.Name]
		if !ok {
			i = len(out)
			index[set.Name] = i
			out = append(out, set)
		}
		out[i].Rules = append(out[i].Rules, r)
	}
	for i := range out {
		slices.SortStableFunc(out[i].Rules, func(a, b bitbucket.BranchRestriction) int { return cmp.Compare(order(&a), order(&b)) })
	}
	slices.SortFunc(out, func(a, b ruleset) int {
		if (a.BranchType == "") != (b.BranchType == "") {
			if a.BranchType == "" {
				return -1
			}
			return 1
		}
		return cmp.Compare(a.Name, b.Name)
	})
	return out
}
