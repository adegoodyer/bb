package root

import (
	"fmt"
	"strings"

	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/iostreams"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const manualURL = "https://github.com/adegoodyer/bb/tree/master/docs/commands"

type helpSection struct {
	title string
	body  string
}

// helpFunc renders help in gh's layout: uppercase headings, "name:" command lists.
func helpFunc(ios *iostreams.IOStreams) func(*cobra.Command, []string) {
	return func(cmd *cobra.Command, _ []string) {
		cs := ios.ColorScheme()
		var sections []helpSection

		long := cmd.Long
		if long == "" {
			long = cmd.Short
		}
		if long != "" {
			sections = append(sections, helpSection{body: strings.TrimRight(long, "\n")})
		}
		sections = append(sections, helpSection{"USAGE", cmd.UseLine()})
		if aliases := cmdutil.AliasList(cmd); aliases != "" {
			sections = append(sections, helpSection{"ALIASES", aliases})
		}

		if cmd.HasAvailableSubCommands() {
			if !cmd.HasParent() {
				for _, g := range cmd.Groups() {
					if g.ID == topicGroup {
						continue
					}
					if list := commandList(cmd, g.ID); list != "" {
						sections = append(sections, helpSection{g.Title, list})
					}
				}
				if list := commandList(cmd, ""); list != "" {
					sections = append(sections, helpSection{"ADDITIONAL COMMANDS", list})
				}
				if list := commandList(cmd, topicGroup); list != "" {
					sections = append(sections, helpSection{"HELP TOPICS", list})
				}
			} else if list := commandList(cmd, "*"); list != "" {
				sections = append(sections, helpSection{"AVAILABLE COMMANDS", list})
			}
		}

		if flags := flagUsages(cmd.LocalFlags()); flags != "" {
			sections = append(sections, helpSection{"FLAGS", dedent(flags)})
		}
		if flags := flagUsages(cmd.InheritedFlags()); flags != "" {
			sections = append(sections, helpSection{"INHERITED FLAGS", dedent(flags)})
		}
		if fields := cmd.Annotations[cmdutil.JSONFieldsAnnotation]; fields != "" {
			sections = append(sections, helpSection{"JSON FIELDS", cmdutil.WrapFieldList(strings.Split(fields, ","), 78)})
		}
		if cmd.Example != "" {
			sections = append(sections, helpSection{"EXAMPLES", strings.TrimRight(cmd.Example, "\n")})
		}
		sections = append(sections, helpSection{"LEARN MORE", heredocLines(
			"Use `bb <command> <subcommand> --help` for more information about a command.",
			"Read the manual at "+manualURL,
		)})

		out := ios.Out
		for _, s := range sections {
			if s.title != "" {
				fmt.Fprintln(out, cs.Bold(s.title))
				fmt.Fprintln(out, indent(s.body, "  "))
			} else {
				fmt.Fprintln(out, s.body)
			}
			fmt.Fprintln(out)
		}
	}
}

// commandList lists available subcommands in groupID ("" = ungrouped, "*" = all).
func commandList(cmd *cobra.Command, groupID string) string {
	var b strings.Builder
	for _, c := range cmd.Commands() {
		if !c.IsAvailableCommand() || (groupID != "*" && c.GroupID != groupID) {
			continue
		}
		fmt.Fprintf(&b, "%-14s %s\n", c.Name()+":", c.Short)
	}
	return strings.TrimRight(b.String(), "\n")
}

func flagUsages(fs *pflag.FlagSet) string {
	return strings.TrimRight(cmdutil.FlagUsages(fs), "\n")
}

func dedent(s string) string {
	lines := strings.Split(s, "\n")
	minIndent := -1
	for _, l := range lines {
		if strings.TrimSpace(l) == "" {
			continue
		}
		n := len(l) - len(strings.TrimLeft(l, " "))
		if minIndent < 0 || n < minIndent {
			minIndent = n
		}
	}
	for i, l := range lines {
		if len(l) >= minIndent {
			lines[i] = l[minIndent:]
		}
	}
	return strings.Join(lines, "\n")
}

func indent(s, prefix string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		if l != "" {
			lines[i] = prefix + l
		}
	}
	return strings.Join(lines, "\n")
}

func heredocLines(lines ...string) string { return strings.Join(lines, "\n") }
