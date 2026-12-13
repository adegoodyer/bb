package root_test

import (
	"strings"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
)

func TestHelpTopicExitCodes(t *testing.T) {
	e := cmdtest.New(t)
	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "help exit-codes"); err != nil {
		t.Fatal(err)
	}
	want := "bb follows normal conventions regarding exit codes.\n\n" +
		"- If a command completes successfully, the exit code will be 0\n\n" +
		"- If a command fails for any reason, the exit code will be 1\n\n" +
		"- If a command is running but gets cancelled, the exit code will be 2\n\n" +
		"- If a command requires authentication, the exit code will be 4\n\n" +
		"- `bb pr checks` exits with 8 when checks are still pending\n\n" +
		"NOTE: It is possible that a particular command may have more exit codes, so it is a good\n" +
		"practice to check documentation for the command if you are relying on exit codes to\n" +
		"control some behavior.\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
	}
}

func TestHelpTopicsContent(t *testing.T) {
	tests := []struct{ topic, mustContain string }{
		{"environment", "BB_TOKEN"},
		{"environment", "BB_PAGER"},
		{"formatting", "--jq"},
		{"formatting", "tablerow"},
		{"reference", "bb pr merge [<number> | <url> | <branch>]"},
		{"reference", "bb repo list [<workspace>]"},
		{"reference", "Aliases\n\nbb pipeline ls, bb pipelines ls, bb run ls\n\n"},
	}
	for _, tt := range tests {
		t.Run(tt.topic+"/"+tt.mustContain, func(t *testing.T) {
			e := cmdtest.New(t)
			if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "help "+tt.topic); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(e.Stdout.String(), tt.mustContain) {
				t.Errorf("%s topic lacks %q:\n%s", tt.topic, tt.mustContain, e.Stdout.String())
			}
		})
	}
}

func TestRootHelpListsTopicsLast(t *testing.T) {
	e := cmdtest.New(t)
	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "--help"); err != nil {
		t.Fatal(err)
	}
	want := "HELP TOPICS\n" +
		"  environment:   Environment variables that can be used with bb\n" +
		"  exit-codes:    Exit codes used by bb\n" +
		"  formatting:    Formatting options for JSON data exported from bb\n" +
		"  reference:     A comprehensive reference of all bb commands\n\n" +
		"FLAGS\n"
	out := e.Stdout.String()
	if !strings.Contains(out, want) {
		t.Errorf("help:\n%s\nwant section:\n%s", out, want)
	}
	if strings.Index(out, "ADDITIONAL COMMANDS") > strings.Index(out, "HELP TOPICS") {
		t.Errorf("HELP TOPICS should come after ADDITIONAL COMMANDS")
	}
}
