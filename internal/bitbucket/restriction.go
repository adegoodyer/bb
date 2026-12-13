package bitbucket

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
)

// BranchRestriction is one rule about the branches it matches.
type BranchRestriction struct {
	ID              int       `json:"id"`
	Kind            string    `json:"kind"`
	BranchMatchKind string    `json:"branch_match_kind"` // glob or branching_model
	BranchType      string    `json:"branch_type"`       // feature, production...; only for branching_model
	Pattern         string    `json:"pattern"`           // only for glob
	Value           *int      `json:"value"`
	Users           []Account `json:"users"`
	Groups          []struct {
		Name string `json:"name"`
		Slug string `json:"slug"`
	} `json:"groups"`
}

// BranchingModel says which branches are of which type.
type BranchingModel struct {
	Development *ModelBranch `json:"development"`
	Production  *ModelBranch `json:"production"` // nil unless it's turned on
	BranchTypes []struct {
		Kind   string `json:"kind"`
		Prefix string `json:"prefix"`
	} `json:"branch_types"`
}

type ModelBranch struct {
	Name string `json:"name"`
}

// IsType reports whether a branch is of a type that restrictions can be for.
func (m *BranchingModel) IsType(branch, branchType string) bool {
	switch branchType {
	case "development":
		return m.Development != nil && m.Development.Name == branch
	case "production":
		return m.Production != nil && m.Production.Name == branch
	}
	for _, t := range m.BranchTypes {
		if t.Kind == branchType {
			return t.Prefix != "" && strings.HasPrefix(branch, t.Prefix)
		}
	}
	return false
}

// MatchBranchPattern matches as Bitbucket does: "*" is any characters, slashes
// included, and there are no other wildcards.
func MatchBranchPattern(pattern, branch string) bool {
	parts := strings.Split(pattern, "*")
	for i := range parts {
		parts[i] = regexp.QuoteMeta(parts[i])
	}
	re, err := regexp.Compile("^(?s:" + strings.Join(parts, ".*") + ")$")
	return err == nil && re.MatchString(branch)
}

// ListBranchRestrictions lists those set on the repository. Bitbucket's API has
// none of those inherited from the project.
func (c *Client) ListBranchRestrictions(ctx context.Context, workspace, slug string) ([]BranchRestriction, error) {
	var out []BranchRestriction
	err := c.Paginate(ctx, repoPath(workspace, slug)+"/branch-restrictions?pagelen=100", func(values json.RawMessage) (bool, error) {
		var page []BranchRestriction
		if err := json.Unmarshal(values, &page); err != nil {
			return false, err
		}
		out = append(out, page...)
		return true, nil
	})
	return out, err
}

func (c *Client) EffectiveBranchingModel(ctx context.Context, workspace, slug string) (*BranchingModel, error) {
	var m BranchingModel
	if err := c.REST(ctx, http.MethodGet, repoPath(workspace, slug)+"/effective-branching-model", nil, &m); err != nil {
		return nil, err
	}
	return &m, nil
}
