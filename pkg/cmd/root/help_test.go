package root_test

import (
	"strings"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
)

func TestRootHelp(t *testing.T) {
	e := cmdtest.New(t)
	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "--help"); err != nil {
		t.Fatal(err)
	}
	want := `Work seamlessly with Bitbucket from the command line.

USAGE
  bb <command> <subcommand> [flags]

CORE COMMANDS
  auth:          Authenticate bb with Bitbucket
  browse:        Open repositories, pull requests, and more in the browser
  gist:          Manage snippets
  pr:            Manage pull requests
  repo:          Manage repositories

PIPELINES COMMANDS
  cache:         Manage Bitbucket Pipelines caches
  run:           View details about pipeline runs
  schedule:      Manage pipeline schedules
  secret:        Manage Bitbucket Pipelines secrets
  variable:      Manage Bitbucket Pipelines variables
  workflow:      View details about the pipelines in bitbucket-pipelines.yml

ADDITIONAL COMMANDS
  api:           Make an authenticated Bitbucket API request
  completion:    Generate shell completion scripts
  config:        Manage configuration for bb
  downloads:     Manage files in a repository's Downloads
  gpg-key:       Manage GPG keys
  org:           Manage workspaces
  ruleset:       View info about repo rulesets
  search:        Search for repositories, pull requests, and code
  ssh-key:       Manage SSH keys
  status:        Print information about relevant pull requests across repositories

HELP TOPICS
  environment:   Environment variables that can be used with bb
  exit-codes:    Exit codes used by bb
  formatting:    Formatting options for JSON data exported from bb
  reference:     A comprehensive reference of all bb commands

FLAGS
  --help      Show help for command
  --version   Show bb version

EXAMPLES
  $ bb auth login
  $ bb api user

LEARN MORE
  Use ` + "`bb <command> <subcommand> --help`" + ` for more information about a command.
  Read the manual at https://github.com/adegoodyer/bb/tree/master/docs/commands

`
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
	}
}

func TestGroupHelp(t *testing.T) {
	e := cmdtest.New(t)
	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth --help"); err != nil {
		t.Fatal(err)
	}
	want := `Authenticate bb with Bitbucket

USAGE
  bb auth <command> [flags]

AVAILABLE COMMANDS
  login:         Log in to Bitbucket
  logout:        Log out of a Bitbucket account
  setup-git:     Setup git with bb
  status:        Display active account and authentication state
  switch:        Switch active Bitbucket account
  token:         Print the authentication token bb uses

INHERITED FLAGS
  --help   Show help for command

LEARN MORE
  Use ` + "`bb <command> <subcommand> --help`" + ` for more information about a command.
  Read the manual at https://github.com/adegoodyer/bb/tree/master/docs/commands

`
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
	}
}

func TestLeafHelp(t *testing.T) {
	e := cmdtest.New(t)
	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth status --help"); err != nil {
		t.Fatal(err)
	}
	want := `Display the authentication state of each account bb knows about, checking that its
token is valid. The active account comes first.

This also refreshes the list of workspaces each account belongs to, which decides
the account a command uses. Run it after joining a workspace.

If any account has a problem, the command exits with 1.

To change the active account, see ` + "`bb auth switch`" + `.

USAGE
  bb auth status [flags]

FLAGS
  -a, --active       Display the active account only
  -t, --show-token   Display the auth token

INHERITED FLAGS
  --help   Show help for command

LEARN MORE
  Use ` + "`bb <command> <subcommand> --help`" + ` for more information about a command.
  Read the manual at https://github.com/adegoodyer/bb/tree/master/docs/commands

`
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
	}
}

// Flag help keeps gh's layout whatever pflag does: value names, defaults
// (strings quoted), and no "[=true|false]" on boolean flags.
func TestFlagHelpLayout(t *testing.T) {
	e := cmdtest.New(t)
	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "pr list --help"); err != nil {
		t.Fatal(err)
	}
	want := `FLAGS
  -A, --author string     Filter by author: "@me", nickname, display name or {uuid}
  -B, --base string       Filter by base (destination) branch
  -d, --draft             Filter by draft state
  -H, --head string       Filter by head (source) branch
  -q, --jq expression     Filter JSON output using a jq expression
      --json fields       Output JSON with the specified fields
  -L, --limit int         Maximum number of items to fetch (default 30)
  -S, --search string     Search title and description
  -s, --state string      Filter by state: {open|closed|merged|all} (default "open")
  -t, --template string   Format JSON output using a Go template; see "bb help formatting"
  -w, --web               List pull requests in the web browser
`
	got := e.Stdout.String()
	start := strings.Index(got, "FLAGS\n")
	end := strings.Index(got, "\nINHERITED FLAGS")
	if start < 0 || end < 0 || got[start:end] != want {
		t.Errorf("stdout:\n%s\nwant FLAGS section:\n%s", got, want)
	}
}

// Like gh, a `quoted` word in a boolean flag's usage is shown as its value
// name (pflag 1.1.0 would drop it).
func TestFlagHelpQuotedName(t *testing.T) {
	e := cmdtest.New(t)
	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "cache delete --help"); err != nil {
		t.Fatal(err)
	}
	want := "      --succeed-on-no-caches --all   Return exit code 0 if no caches found. Must be used in conjunction with --all\n"
	if got := e.Stdout.String(); !strings.Contains(got, want) {
		t.Errorf("stdout:\n%s\nwant line:\n%s", got, want)
	}
}

// As gh: after USAGE, with every combination of the parent's aliases.
func TestHelpAliases(t *testing.T) {
	tests := []struct{ args, want string }{
		{"run --help", "USAGE\n  bb run <command> [flags]\n\nALIASES\n  bb pipeline, bb pipelines\n\nAVAILABLE COMMANDS\n"},
		{"run list --help", "USAGE\n  bb run list [flags]\n\nALIASES\n  bb pipeline ls, bb pipelines ls, bb run ls\n\nFLAGS\n"},
		{"pr list --help", "ALIASES\n  bb pr ls\n\nFLAGS\n"},
	}
	for _, tt := range tests {
		t.Run(tt.args, func(t *testing.T) {
			e := cmdtest.New(t)
			if err := cmdtest.Run(root.NewCmdRoot(e.Factory), tt.args); err != nil {
				t.Fatal(err)
			}
			if got := e.Stdout.String(); !strings.Contains(got, tt.want) {
				t.Errorf("stdout:\n%s\nwant section:\n%s", got, tt.want)
			}
		})
	}
}

// Subcommands without aliases of their own have no section, even when their
// parent has some.
func TestHelpNoAliases(t *testing.T) {
	e := cmdtest.New(t)
	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "run view --help"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); strings.Contains(got, "ALIASES") {
		t.Errorf("unexpected ALIASES section:\n%s", got)
	}
}
