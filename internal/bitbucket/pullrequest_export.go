package bitbucket

import "strings"

// PullRequestFields are the `--json` fields for pull requests, named as in gh
// (ADR 0003), plus Bitbucket-only closeSourceBranch, participants and taskCount.
var PullRequestFields = []string{
	"additions", "author", "baseRefName", "body", "changedFiles", "closeSourceBranch", "comments",
	"createdAt", "deletions", "headRefName", "headRefOid", "headRepository", "isDraft", "mergeCommit",
	"number", "participants", "reviewDecision", "reviewRequests", "reviews", "state", "taskCount",
	"title", "updatedAt", "url",
}

// NeedsDiffstat and NeedsComments tell commands which extra calls --json requires.
func NeedsDiffstat(fields []string) bool {
	return hasAny(fields, "additions", "deletions", "changedFiles")
}

func NeedsComments(fields []string) bool { return hasAny(fields, "comments") }

func hasAny(fields []string, want ...string) bool {
	for _, f := range fields {
		for _, w := range want {
			if f == w {
				return true
			}
		}
	}
	return false
}

func exportAccount(a Account) map[string]any {
	return map[string]any{"login": a.Nickname, "name": a.DisplayName, "accountId": a.AccountID}
}

func (pr *PullRequest) ExportData(fields []string) map[string]any {
	data := map[string]any{}
	for _, f := range fields {
		switch f {
		case "additions", "deletions", "changedFiles":
			if pr.Diffstat != nil {
				data[f] = map[string]int{"additions": pr.Diffstat.Additions, "deletions": pr.Diffstat.Deletions, "changedFiles": len(pr.Diffstat.Files)}[f]
			}
		case "author":
			data[f] = exportAccount(pr.Author)
		case "baseRefName":
			data[f] = pr.Destination.Branch.Name
		case "body":
			data[f] = pr.Description
		case "closeSourceBranch":
			data[f] = pr.CloseSourceBranch
		case "comments":
			comments := make([]map[string]any, 0, len(pr.Comments))
			for _, c := range pr.Comments {
				m := map[string]any{"author": exportAccount(c.User), "body": c.Content.Raw, "createdAt": ghTime(c.CreatedOn)}
				if c.Inline != nil {
					// As in GitHub's API: line is null for a comment on the whole file.
					m["path"], m["line"], m["startLine"], m["diffSide"] = c.Inline.Path, nil, nil, "RIGHT"
					start, end, old := c.Inline.Lines()
					if end > 0 {
						m["line"] = end
					}
					if start != end {
						m["startLine"] = start
					}
					if old {
						m["diffSide"] = "LEFT"
					}
				}
				comments = append(comments, m)
			}
			data[f] = comments
		case "createdAt":
			data[f] = ghTime(pr.CreatedOn)
		case "headRefName":
			data[f] = pr.Source.Branch.Name
		case "headRefOid":
			if pr.Source.Commit != nil {
				data[f] = pr.Source.Commit.Hash
			} else {
				data[f] = ""
			}
		case "headRepository":
			ws, slug, _ := strings.Cut(pr.HeadRepoFullName(), "/")
			data[f] = map[string]any{"name": slug, "owner": map[string]any{"login": ws}}
		case "isDraft":
			data[f] = pr.Draft
		case "mergeCommit":
			if pr.MergeCommit == nil {
				data[f] = nil
			} else {
				data[f] = map[string]any{"oid": pr.MergeCommit.Hash}
			}
		case "number":
			data[f] = pr.ID
		case "participants":
			ps := make([]map[string]any, 0, len(pr.Participants))
			for _, p := range pr.Participants {
				m := exportAccount(p.User)
				m["role"], m["approved"], m["state"] = p.Role, p.Approved, p.State
				ps = append(ps, m)
			}
			data[f] = ps
		case "reviewDecision":
			data[f] = pr.ReviewDecision()
		case "reviewRequests":
			rs := make([]map[string]any, 0, len(pr.Reviewers))
			for _, r := range pr.Reviewers {
				rs = append(rs, exportAccount(r))
			}
			data[f] = rs
		case "reviews":
			rs := []map[string]any{}
			for _, p := range pr.Participants {
				state := ""
				switch {
				case p.State != nil && *p.State == "changes_requested":
					state = "CHANGES_REQUESTED"
				case p.Approved:
					state = "APPROVED"
				default:
					continue
				}
				rs = append(rs, map[string]any{"author": exportAccount(p.User), "state": state})
			}
			data[f] = rs
		case "state":
			data[f] = pr.GHState()
		case "taskCount":
			data[f] = pr.TaskCount
		case "title":
			data[f] = pr.Title
		case "updatedAt":
			data[f] = ghTime(pr.UpdatedOn)
		case "url":
			data[f] = pr.Links.HTML.Href
		}
	}
	return data
}
