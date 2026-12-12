// Package iostreams wraps stdin/stdout/stderr with terminal and colour detection.
package iostreams

import (
	"bytes"
	"io"
	"os"
	"os/exec"

	"github.com/cli/go-gh/v2/pkg/term"
)

type IOStreams struct {
	In     io.Reader
	Out    io.Writer
	ErrOut io.Writer

	stdinTTY  bool
	stdoutTTY bool
	stderrTTY bool
	color     bool
	width     int
	theme     string

	pagerCmd     string
	pagerProcess *exec.Cmd
	originalOut  io.Writer
}

func System() *IOStreams {
	t := term.FromEnv()
	w, _, err := t.Size()
	if err != nil {
		w = 80
	}
	return &IOStreams{
		In:        os.Stdin,
		Out:       t.Out(),
		ErrOut:    t.ErrOut(),
		stdinTTY:  term.IsTerminal(os.Stdin),
		stdoutTTY: t.IsTerminalOutput(),
		stderrTTY: term.IsTerminal(os.Stderr),
		color:     t.IsColorEnabled(),
		width:     w,
		theme:     t.Theme(),
	}
}

// Test returns streams backed by buffers; every stream starts as non-TTY.
func Test() (*IOStreams, *bytes.Buffer, *bytes.Buffer, *bytes.Buffer) {
	in, out, errOut := &bytes.Buffer{}, &bytes.Buffer{}, &bytes.Buffer{}
	return &IOStreams{In: in, Out: out, ErrOut: errOut, width: 80, theme: "none"}, in, out, errOut
}

func (s *IOStreams) IsStdinTTY() bool   { return s.stdinTTY }
func (s *IOStreams) IsStdoutTTY() bool  { return s.stdoutTTY }
func (s *IOStreams) IsStderrTTY() bool  { return s.stderrTTY }
func (s *IOStreams) ColorEnabled() bool { return s.color }
func (s *IOStreams) TerminalWidth() int { return s.width }

// TerminalTheme is "dark", "light" or "none", for markdown rendering.
func (s *IOStreams) TerminalTheme() string { return s.theme }

func (s *IOStreams) SetStdinTTY(v bool)     { s.stdinTTY = v }
func (s *IOStreams) SetStdoutTTY(v bool)    { s.stdoutTTY = v }
func (s *IOStreams) SetStderrTTY(v bool)    { s.stderrTTY = v }
func (s *IOStreams) SetColorEnabled(v bool) { s.color = v }

// SetTerminalWidth overrides the detected width (tests).
func (s *IOStreams) SetTerminalWidth(w int) { s.width = w }

// CanPrompt is true when both stdin and stdout are terminals.
func (s *IOStreams) CanPrompt() bool { return s.stdinTTY && s.stdoutTTY }
