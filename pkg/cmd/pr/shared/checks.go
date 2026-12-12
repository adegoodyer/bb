package shared

import (
	"fmt"

	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/pkg/iostreams"
)

// ChecksSummary matches gh: "× 1/3 checks failing", "- Checks pending", "✓ Checks passing".
func ChecksSummary(cs *iostreams.ColorScheme, statuses []bitbucket.CommitStatus) string {
	if len(statuses) == 0 {
		return ""
	}
	failed, pending := 0, 0
	for _, s := range statuses {
		switch s.State {
		case "FAILED", "STOPPED":
			failed++
		case "INPROGRESS":
			pending++
		}
	}
	switch {
	case failed > 0:
		return cs.Red(fmt.Sprintf("× %d/%d checks failing", failed, len(statuses)))
	case pending > 0:
		return cs.Yellow("- Checks pending")
	}
	return cs.Green("✓ Checks passing")
}
