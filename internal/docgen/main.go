// Command docgen writes markdown command reference to the given directory.
package main

import (
	"fmt"
	"os"

	"github.com/adegoodyer/bb/pkg/cmd/factory"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/spf13/cobra/doc"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: docgen <dir>")
		os.Exit(2)
	}
	dir := os.Args[1]
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	cmd := root.NewCmdRoot(factory.New("dev", ""))
	cmd.DisableAutoGenTag = true
	if err := doc.GenMarkdownTree(cmd, dir); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
