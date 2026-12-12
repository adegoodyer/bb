package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/AlecAivazis/survey/v2/terminal"
	"github.com/adegoodyer/bb/internal/build"
	"github.com/adegoodyer/bb/pkg/cmd/factory"
	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdutil"
)

// Exit codes match gh.
const (
	exitOK      = 0
	exitError   = 1
	exitCancel  = 2
	exitAuth    = 4
	exitPending = 8
)

func main() {
	os.Exit(run())
}

func run() int {
	f := factory.New(build.Version, build.Date)
	cmd := root.NewCmdRoot(f)
	stderr := f.IOStreams.ErrOut

	c, err := cmd.ExecuteContextC(context.Background())
	if err == nil {
		return exitOK
	}
	var authErr *cmdutil.AuthError
	var flagErr *cmdutil.FlagError
	var noResults cmdutil.NoResultsError
	switch {
	case errors.As(err, &noResults):
		if f.IOStreams.IsStdoutTTY() {
			fmt.Fprintln(stderr, noResults.Error())
		}
		return exitOK
	case errors.Is(err, cmdutil.ErrSilent):
		return exitError
	case errors.Is(err, cmdutil.ErrPending):
		return exitPending
	case errors.Is(err, cmdutil.ErrCancel), errors.Is(err, terminal.InterruptErr):
		return exitCancel
	case errors.As(err, &authErr):
		fmt.Fprintln(stderr, err)
		return exitAuth
	case errors.As(err, &flagErr) || strings.HasPrefix(err.Error(), "unknown command ") ||
		strings.HasPrefix(err.Error(), "unknown flag") || strings.HasPrefix(err.Error(), "unknown shorthand flag"):
		fmt.Fprintln(stderr, err)
		if !strings.HasSuffix(err.Error(), "\n") {
			fmt.Fprintln(stderr)
		}
		fmt.Fprintln(stderr, c.UsageString())
		return exitError
	}
	fmt.Fprintln(stderr, err)
	return exitError
}
