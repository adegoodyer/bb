package iostreams

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
)

// SetPager sets the pager command; "" or "cat" disables paging.
func (s *IOStreams) SetPager(cmd string) { s.pagerCmd = cmd }

// StartPager sends Out through the pager when stdout is a terminal.
func (s *IOStreams) StartPager() error {
	if !s.stdoutTTY || s.pagerCmd == "" || s.pagerCmd == "cat" || s.pagerProcess != nil {
		return nil
	}
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		args := strings.Fields(s.pagerCmd)
		cmd = exec.Command(args[0], args[1:]...)
	} else {
		cmd = exec.Command("sh", "-c", s.pagerCmd)
	}
	env := os.Environ()
	if _, ok := os.LookupEnv("LESS"); !ok {
		env = append(env, "LESS=FRX")
	}
	if _, ok := os.LookupEnv("LV"); !ok {
		env = append(env, "LV=-c")
	}
	cmd.Env = env
	cmd.Stdout = s.Out
	cmd.Stderr = s.ErrOut
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	s.pagerProcess = cmd
	s.originalOut = s.Out
	s.Out = &pagerWriter{in}
	return nil
}

// StopPager waits for the pager to exit and restores Out.
func (s *IOStreams) StopPager() {
	if s.pagerProcess == nil {
		return
	}
	_ = s.Out.(*pagerWriter).Close()
	_ = s.pagerProcess.Wait()
	s.Out = s.originalOut
	s.pagerProcess = nil
}

// pagerWriter turns EPIPE (the user quit the pager) into a silent stop.
type pagerWriter struct{ io.WriteCloser }

func (w *pagerWriter) Write(p []byte) (int, error) {
	n, err := w.WriteCloser.Write(p)
	if err != nil && (errors.Is(err, io.ErrClosedPipe) || errors.Is(err, syscall.EPIPE)) {
		return n, ErrClosedPagerPipe
	}
	return n, err
}

// ErrClosedPagerPipe means the pager exited before all output was written.
var ErrClosedPagerPipe = errors.New("pager closed")
