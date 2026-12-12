package bitbucket

// RunFields are the `--json` fields for runs, named as in gh's `run` commands.
var RunFields = []string{
	"conclusion", "createdAt", "creator", "event", "headBranch", "headSha", "id", "jobs",
	"name", "number", "status", "updatedAt", "url", "workflowName",
}

// PipelineExport binds a pipeline to its repository for URLs.
type PipelineExport struct {
	*Pipeline
	Workspace, Slug string
}

func (p PipelineExport) ExportData(fields []string) map[string]any {
	status, conclusion := p.GHStatus()
	data := map[string]any{}
	for _, f := range fields {
		switch f {
		case "conclusion":
			data[f] = conclusion
		case "createdAt":
			data[f] = ghTime(p.CreatedOn)
		case "creator":
			data[f] = exportAccount(p.Creator)
		case "event":
			data[f] = p.Event()
		case "headBranch":
			data[f] = p.Branch()
		case "headSha":
			if p.Target.Commit != nil {
				data[f] = p.Target.Commit.Hash
			} else {
				data[f] = ""
			}
		case "id":
			data[f] = p.UUID
		case "jobs":
			jobs := make([]map[string]any, 0, len(p.Steps))
			for _, s := range p.Steps {
				st, c := s.GHStatus()
				j := map[string]any{"databaseId": s.UUID, "name": s.Name, "status": st, "conclusion": c}
				if s.StartedOn != nil {
					j["startedAt"] = ghTime(*s.StartedOn)
				}
				if s.CompletedOn != nil {
					j["completedAt"] = ghTime(*s.CompletedOn)
				}
				jobs = append(jobs, j)
			}
			data[f] = jobs
		case "name", "workflowName":
			data[f] = p.Name()
		case "number":
			data[f] = p.BuildNumber
		case "status":
			data[f] = status
		case "updatedAt":
			if p.CompletedOn != nil {
				data[f] = ghTime(*p.CompletedOn)
			} else {
				data[f] = ghTime(p.CreatedOn)
			}
		case "url":
			data[f] = RunURL(p.Workspace, p.Slug, p.BuildNumber)
		}
	}
	return data
}
