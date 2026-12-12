package root_test

import (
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
  secret:        Manage Bitbucket Pipelines secrets
  variable:      Manage Bitbucket Pipelines variables
  workflow:      View details about the pipelines in bitbucket-pipelines.yml

ADDITIONAL COMMANDS
  api:           Make an authenticated Bitbucket API request
  completion:    Generate shell completion scripts
  config:        Manage configuration for bb
  gpg-key:       Manage GPG keys
  org:           Manage workspaces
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
  logout:        Log out of Bitbucket
  setup-git:     Setup git with bb
  status:        Display active account and authentication state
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
	want := `Display the authentication state of bb, checking that the stored or
environment token is valid.

USAGE
  bb auth status [flags]

FLAGS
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
