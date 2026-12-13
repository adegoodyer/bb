// Command docgen writes markdown command reference to the given directory.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/adegoodyer/bb/pkg/cmd/factory"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
	"github.com/spf13/cobra/doc"
	"github.com/spf13/pflag"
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
	if err := fixPages(cmd, dir); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// fixPages makes cobra/doc's pages match `--help`: it swaps the flag blocks,
// which use pflag's layout, for bb's own (cmdutil.FlagUsages), and adds the
// aliases, which cobra/doc leaves out.
func fixPages(cmd *cobra.Command, dir string) error {
	for _, c := range cmd.Commands() {
		if !c.IsAvailableCommand() || c.IsAdditionalHelpTopicCommand() {
			continue
		}
		if err := fixPages(c, dir); err != nil {
			return err
		}
	}
	path := filepath.Join(dir, strings.ReplaceAll(cmd.CommandPath(), " ", "_")+".md")
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	s := string(b)
	for _, fs := range []*pflag.FlagSet{cmd.NonInheritedFlags(), cmd.InheritedFlags()} {
		if !fs.HasAvailableFlags() {
			continue
		}
		old := "```\n" + fs.FlagUsages() + "```\n"
		if !strings.Contains(s, old) {
			return fmt.Errorf("%s: flag block not found", path)
		}
		s = strings.Replace(s, old, "```\n"+cmdutil.FlagUsages(fs)+"```\n", 1)
	}
	if aliases := cmdutil.AliasList(cmd); aliases != "" {
		i := nextSection(s)
		if i < 0 {
			return fmt.Errorf("%s: no section to put aliases before", path)
		}
		s = s[:i] + "### Aliases\n\n```\n" + aliases + "\n```\n\n" + s[i:]
	}
	return os.WriteFile(path, []byte(s), 0o644)
}

// nextSection finds the first heading after the synopsis and usage, or -1.
func nextSection(page string) int {
	for _, h := range []string{"### Examples\n", "### Options\n", "### Options inherited from parent commands\n", "### SEE ALSO\n"} {
		if i := strings.Index(page, "\n"+h); i >= 0 {
			return i + 1
		}
	}
	return -1
}
