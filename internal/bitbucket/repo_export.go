package bitbucket

import (
	"strings"
	"time"
)

// RepositoryFields are the `--json` fields for repositories, named as in gh.
var RepositoryFields = []string{
	"createdAt", "defaultBranchRef", "description", "diskUsage", "homepageUrl", "id", "isFork",
	"isPrivate", "name", "nameWithOwner", "owner", "parent", "primaryLanguage", "project",
	"sshUrl", "updatedAt", "url", "visibility",
}

// NameWithOwner is "workspace/slug".
func (r *Repository) NameWithOwner() string { return r.Workspace.Slug + "/" + r.Slug }

func ghTime(t time.Time) string { return t.UTC().Truncate(time.Second).Format(time.RFC3339) }

func (r *Repository) ExportData(fields []string) map[string]any {
	data := map[string]any{}
	for _, f := range fields {
		switch f {
		case "createdAt":
			data[f] = ghTime(r.CreatedOn)
		case "updatedAt":
			data[f] = ghTime(r.UpdatedOn)
		case "defaultBranchRef":
			data[f] = map[string]any{"name": r.DefaultBranch()}
		case "description":
			data[f] = r.Description
		case "diskUsage":
			data[f] = r.Size / 1024
		case "homepageUrl":
			data[f] = r.Website
		case "id":
			data[f] = r.UUID
		case "isFork":
			data[f] = r.Parent != nil
		case "isPrivate":
			data[f] = r.IsPrivate
		case "name":
			data[f] = r.Slug
		case "nameWithOwner":
			data[f] = r.NameWithOwner()
		case "owner":
			data[f] = map[string]any{"id": r.Workspace.UUID, "login": r.Workspace.Slug}
		case "parent":
			if r.Parent == nil {
				data[f] = nil
			} else {
				ws, slug, _ := strings.Cut(r.Parent.FullName, "/")
				data[f] = map[string]any{"name": slug, "owner": map[string]any{"login": ws}}
			}
		case "primaryLanguage":
			if r.Language == "" {
				data[f] = nil
			} else {
				data[f] = map[string]any{"name": r.Language}
			}
		case "project":
			if r.Project == nil {
				data[f] = nil
			} else {
				data[f] = map[string]any{"key": r.Project.Key, "name": r.Project.Name}
			}
		case "sshUrl":
			data[f] = r.CloneURL("ssh")
		case "url":
			data[f] = r.Links.HTML.Href
		case "visibility":
			if r.IsPrivate {
				data[f] = "PRIVATE"
			} else {
				data[f] = "PUBLIC"
			}
		}
	}
	return data
}
