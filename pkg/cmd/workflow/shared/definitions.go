// Package shared reads the pipelines defined in bitbucket-pipelines.yml.
package shared

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"go.yaml.in/yaml/v3"
)

const File = "bitbucket-pipelines.yml"

// Definition is one pipeline in bitbucket-pipelines.yml.
type Definition struct {
	Name    string // "default", "branches: main", "custom: deploy"
	Type    string // default, branch, tag, pull-request, custom
	Pattern string
	node    *yaml.Node
}

type Variable struct {
	Name, Default string
}

var sectionTypes = map[string]string{
	"branches": "branch", "tags": "tag", "pull-requests": "pull-request", "custom": "custom", "bookmarks": "bookmark",
}

// Load reads bitbucket-pipelines.yml at ref (default: the main branch).
func Load(ctx context.Context, client *bitbucket.Client, repo bbrepo.Repo, ref string) ([]Definition, string, error) {
	if ref == "" {
		r, err := client.GetRepository(ctx, repo.Workspace, repo.Name)
		if err != nil {
			return nil, "", err
		}
		ref = r.DefaultBranch()
	}
	raw, err := client.GetFile(ctx, repo.Workspace, repo.Name, ref, File)
	var httpErr *bitbucket.HTTPError
	if errors.As(err, &httpErr) && httpErr.StatusCode == 404 {
		return nil, ref, fmt.Errorf("no %s on %s in %s", File, ref, repo.FullName())
	}
	if err != nil {
		return nil, ref, err
	}
	defs, err := parse(raw)
	return defs, ref, err
}

func parse(raw []byte) ([]Definition, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("invalid %s: %w", File, err)
	}
	if len(doc.Content) == 0 {
		return nil, nil
	}
	pipelines := mapValue(doc.Content[0], "pipelines")
	if pipelines == nil || pipelines.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("%s has no pipelines section", File)
	}
	var defs []Definition
	for i := 0; i+1 < len(pipelines.Content); i += 2 {
		section, value := pipelines.Content[i].Value, pipelines.Content[i+1]
		if section == "default" {
			defs = append(defs, Definition{Name: "default", Type: "default", node: value})
			continue
		}
		typ, ok := sectionTypes[section]
		if !ok || value.Kind != yaml.MappingNode {
			continue
		}
		for j := 0; j+1 < len(value.Content); j += 2 {
			pattern := value.Content[j].Value
			defs = append(defs, Definition{Name: section + ": " + pattern, Type: typ, Pattern: pattern, node: value.Content[j+1]})
		}
	}
	return defs, nil
}

func mapValue(n *yaml.Node, key string) *yaml.Node {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}

// Steps lists step names; steps inside a stage are prefixed "Stage: ".
func (d Definition) Steps() []string {
	var out []string
	var walk func(items *yaml.Node, prefix string)
	stepName := func(step *yaml.Node) string {
		if n := mapValue(step, "name"); n != nil && n.Value != "" {
			return n.Value
		}
		return "(unnamed step)"
	}
	walk = func(items *yaml.Node, prefix string) {
		if items == nil || items.Kind != yaml.SequenceNode {
			return
		}
		for _, item := range items.Content {
			if s := mapValue(item, "step"); s != nil {
				out = append(out, prefix+stepName(s))
			}
			if p := mapValue(item, "parallel"); p != nil {
				if steps := mapValue(p, "steps"); steps != nil {
					p = steps
				}
				walk(p, prefix)
			}
			if st := mapValue(item, "stage"); st != nil {
				name := "Stage"
				if n := mapValue(st, "name"); n != nil {
					name = n.Value
				}
				walk(mapValue(st, "steps"), name+": ")
			}
		}
	}
	walk(d.node, "")
	return out
}

// Variables are those declared by a custom pipeline (`- variables:` as its first item).
func (d Definition) Variables() []Variable {
	if d.node == nil || d.node.Kind != yaml.SequenceNode {
		return nil
	}
	var out []Variable
	for _, item := range d.node.Content {
		vars := mapValue(item, "variables")
		if vars == nil || vars.Kind != yaml.SequenceNode {
			continue
		}
		for _, v := range vars.Content {
			name := mapValue(v, "name")
			if name == nil {
				continue
			}
			def := ""
			if d := mapValue(v, "default"); d != nil {
				def = d.Value
			}
			out = append(out, Variable{Name: name.Value, Default: def})
		}
	}
	return out
}

func (d Definition) YAML() (string, error) {
	b, err := yaml.Marshal(d.node)
	return string(b), err
}

// Names lists full names, or the patterns of one type.
func Names(defs []Definition, typ string) []string {
	var out []string
	for _, d := range defs {
		if typ == "" {
			out = append(out, d.Name)
		} else if d.Type == typ {
			out = append(out, d.Pattern)
		}
	}
	return out
}

// Find matches a full name ("custom: deploy") or a pattern ("deploy"), preferring custom pipelines.
func Find(defs []Definition, arg string) (*Definition, error) {
	for i := range defs {
		if strings.EqualFold(defs[i].Name, arg) {
			return &defs[i], nil
		}
	}
	var match *Definition
	for i := range defs {
		if defs[i].Pattern == arg && (match == nil || defs[i].Type == "custom") {
			match = &defs[i]
		}
	}
	if match == nil {
		return nil, fmt.Errorf("no pipeline named %q; pipelines: %s", arg, strings.Join(Names(defs, ""), ", "))
	}
	return match, nil
}
