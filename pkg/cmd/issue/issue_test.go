package issue_test

import (
	"strings"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
)

const want = "Bitbucket Cloud removed its issue tracker on 20 August 2026; track issues in Jira instead"

func TestIssueExplainsRemoval(t *testing.T) {
	for _, args := range [][]string{{"issue"}, {"issue", "list"}, {"issue", "create", "--title", "x"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			e := cmdtest.New(t)
			err := cmdtest.RunArgs(root.NewCmdRoot(e.Factory), args...)
			if err == nil || err.Error() != want {
				t.Errorf("err = %v", err)
			}
		})
	}
}

func TestIssueHiddenFromHelp(t *testing.T) {
	e := cmdtest.New(t)
	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "--help"); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(e.Stdout.String(), "issue") {
		t.Errorf("help mentions issue:\n%s", e.Stdout.String())
	}
}
