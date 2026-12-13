package cmdutil

import (
	"slices"
	"strings"

	"github.com/spf13/cobra"
)

// AliasList returns cmd's aliases as full commands, comma-separated, or "" if
// it has none. Like gh, each is listed under every name of its parents:
// "bb pipeline ls, bb pipelines ls, bb run ls".
func AliasList(cmd *cobra.Command) string {
	names := slices.Clone(cmd.Aliases)
	for p := cmd.Parent(); p != nil; p = p.Parent() {
		parents := append([]string{p.Name()}, p.Aliases...)
		slices.Sort(parents)
		var full []string
		for _, name := range names {
			for _, parent := range parents {
				full = append(full, parent+" "+name)
			}
		}
		names = full
	}
	return strings.Join(names, ", ")
}
