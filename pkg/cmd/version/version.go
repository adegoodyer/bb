// Package version is `bb version`.
package version

import (
	"fmt"
	"strings"

	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func NewCmdVersion(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:    "version",
		Hidden: true,
		Args:   cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Fprint(f.IOStreams.Out, Format(f.Version, f.Date))
		},
	}
}

// Format matches `gh version`.
func Format(version, date string) string {
	version = strings.TrimPrefix(version, "v")
	dateStr := ""
	if date != "" {
		dateStr = fmt.Sprintf(" (%s)", date)
	}
	return fmt.Sprintf("bb version %s%s\n%s\n", version, dateStr, releaseURL(version))
}

func releaseURL(version string) string {
	const base = "https://github.com/adegoodyer/bb/releases"
	if version == "dev" || strings.Contains(version, "-") {
		return base + "/latest"
	}
	return fmt.Sprintf("%s/tag/v%s", base, version)
}
