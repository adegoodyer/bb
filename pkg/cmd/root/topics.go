package root

import (
	"fmt"
	"strings"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/iostreams"
	"github.com/spf13/cobra"
)

const topicGroup = "help"

var helpTopics = []struct{ name, short, long string }{
	{
		name:  "environment",
		short: "Environment variables that can be used with bb",
		long: heredoc.Doc(`
			BB_TOKEN: an API token or access token for Bitbucket. Setting this avoids being
			prompted to authenticate and takes precedence over previously stored credentials.

			BB_EMAIL: the Atlassian account email that BB_TOKEN belongs to. With it, BB_TOKEN is
			sent as an API token (Basic auth); without it, as an access token (Bearer).

			BB_REPO: specify the Bitbucket repository in the "[WORKSPACE/]REPO" format for commands
			that otherwise operate on a local repository.

			BB_WORKSPACE: the default workspace, overriding the default_workspace setting.

			BB_CONFIG_DIR: the directory where bb stores configuration files. Default:
			"$XDG_CONFIG_HOME/bb" or "$HOME/.config/bb".

			BB_EDITOR, GIT_EDITOR, VISUAL, EDITOR (in order of precedence): the editor tool to use
			for authoring text.

			BB_BROWSER, BROWSER (in order of precedence): the web browser to use for opening links.

			BB_PAGER, PAGER (in order of precedence): a terminal paging program to send standard
			output to, e.g. "less".

			NO_COLOR: set to any value to avoid printing ANSI escape sequences for color output.

			CLICOLOR_FORCE: set to a value other than "0" to keep ANSI colors in output even when
			the output is piped.
		`),
	},
	{
		name:  "exit-codes",
		short: "Exit codes used by bb",
		long: heredoc.Doc(`
			bb follows normal conventions regarding exit codes.

			- If a command completes successfully, the exit code will be 0

			- If a command fails for any reason, the exit code will be 1

			- If a command is running but gets cancelled, the exit code will be 2

			- If a command requires authentication, the exit code will be 4

			- ` + "`bb pr checks`" + ` exits with 8 when checks are still pending

			NOTE: It is possible that a particular command may have more exit codes, so it is a good
			practice to check documentation for the command if you are relying on exit codes to
			control some behavior.
		`),
	},
	{
		name:  "formatting",
		short: "Formatting options for JSON data exported from bb",
		long: heredoc.Doc(`
			By default, bb commands output text in a format that is easy for humans to read and
			tab-separated when piped to another command.

			Some commands support exporting data as JSON with --json, which takes a comma-separated
			list of fields. Run a command with --json and no fields to see the available ones.
			Field names follow gh's where Bitbucket has the same data.

			--jq filters the JSON with a jq expression, for example:

			    bb pr list --json number,title --jq '.[] | "\(.number) \(.title)"'

			--template formats the JSON with a Go template (https://pkg.go.dev/text/template).
			Besides the standard functions, these are available:

			- autocolor: like color, but only when the output is a terminal
			- color <style> <input>: colorize input using https://github.com/mgutz/ansi
			- join <sep> <list>: join values in the list using a separator
			- pluck <field> <list>: collect values of a field from all items in the input
			- tablerow <fields>...: align fields in output vertically
			- tablerender: render fields added by tablerow in place
			- timeago <time>: render a timestamp as relative to now
			- timefmt <format> <time>: format a timestamp using Go's Time.Format function
			- truncate <length> <input>: ensure input fits within length
			- hyperlink <url> <text>: render a terminal hyperlink

			Example:

			    bb pr list --json number,title,headRefName --template \
			      '{{range .}}{{tablerow (printf "#%v" .number) .title .headRefName}}{{end}}'
		`),
	},
	{
		name:  "reference",
		short: "A comprehensive reference of all bb commands",
	},
}

func addHelpTopics(root *cobra.Command, ios *iostreams.IOStreams) {
	root.AddGroup(&cobra.Group{ID: topicGroup, Title: "HELP TOPICS"})
	for _, t := range helpTopics {
		topic := t
		cmd := &cobra.Command{
			Use:     topic.name,
			Short:   topic.short,
			GroupID: topicGroup,
			Args:    cobra.NoArgs,
			Annotations: map[string]string{
				"skipAuthCheck": "true",
			},
			Run: func(cmd *cobra.Command, args []string) { printTopic(ios, root, topic.name, topic.long) },
		}
		cmd.SetHelpFunc(func(c *cobra.Command, _ []string) { printTopic(ios, root, topic.name, topic.long) })
		root.AddCommand(cmd)
	}
}

func printTopic(ios *iostreams.IOStreams, root *cobra.Command, name, long string) {
	if name == "reference" {
		fmt.Fprint(ios.Out, reference(root))
		return
	}
	fmt.Fprint(ios.Out, long)
}

// reference lists every available command with its usage, description, aliases and flags.
func reference(root *cobra.Command) string {
	var b strings.Builder
	b.WriteString("# bb reference\n\n")
	var walk func(*cobra.Command)
	walk = func(c *cobra.Command) {
		for _, sub := range c.Commands() {
			if !sub.IsAvailableCommand() || sub.GroupID == topicGroup {
				continue
			}
			if sub.Runnable() {
				fmt.Fprintf(&b, "## %s\n\n%s\n\n", sub.UseLine(), sub.Short)
				if aliases := cmdutil.AliasList(sub); aliases != "" {
					fmt.Fprintf(&b, "Aliases\n\n%s\n\n", aliases)
				}
				if flags := strings.TrimRight(cmdutil.FlagUsages(sub.NonInheritedFlags()), "\n"); flags != "" {
					fmt.Fprintf(&b, "```\n%s\n```\n\n", dedent(flags))
				}
			}
			walk(sub)
		}
	}
	walk(root)
	return b.String()
}
