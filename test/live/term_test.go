//go:build live

package live

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/creack/pty"
)

// term is bb running in a pseudo-terminal, with a test answering its prompts.
type term struct {
	t      *testing.T
	cmd    string
	tty    *os.File
	done   chan struct{} // closed once bb has exited and its output is read
	code   int
	secret []string // never shown in failures

	mu  sync.Mutex
	raw []byte
	pos int // how much of text() has been matched
}

var (
	ansi = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]|\x1b[78]|\r`)
	// An escape sequence that hasn't been read to its end yet.
	partialANSI = regexp.MustCompile(`\x1b(\[[0-9;?]*)?$`)
)

const (
	keyEnter = "\r"
	keyDown  = "\x1b[B"
	keyCtrlC = "\x03"
)

// term starts bb in a terminal.
func (e *env) term(t *testing.T, args ...string) *term {
	t.Helper()
	cmd := exec.Command(e.bin, args...)
	cmd.Dir = e.dir
	cmd.Env = append(append([]string{}, e.vars...), "TERM=xterm-256color", "BB_PAGER=cat")
	tty, err := pty.StartWithSize(cmd, &pty.Winsize{Rows: 50, Cols: 250})
	if err != nil {
		t.Fatal(err)
	}
	r := &term{t: t, cmd: "bb " + strings.Join(args, " "), tty: tty, done: make(chan struct{}), secret: e.secrets}
	go func() {
		defer close(r.done)
		r.read()
		_ = cmd.Wait()
		r.code = cmd.ProcessState.ExitCode()
	}()
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		<-r.done
		_ = tty.Close()
	})
	return r
}

// read collects the output, answering the prompter when it asks where the cursor is.
func (r *term) read() {
	const where = "\x1b[6n"
	buf := make([]byte, 4096)
	answered := 0
	for {
		n, err := r.tty.Read(buf)
		r.mu.Lock()
		r.raw = append(r.raw, buf[:n]...)
		raw := string(r.raw)
		r.mu.Unlock()
		for {
			i := strings.Index(raw[answered:], where)
			if i < 0 {
				break
			}
			reply := "\x1b[1;1R"
			if strings.HasSuffix(raw[:answered+i], "\x1b[999;999f") { // asking for the terminal's size
				reply = "\x1b[50;250R"
			}
			_, _ = r.tty.WriteString(reply)
			answered += i + len(where)
		}
		if err != nil { // EIO once bb exits
			return
		}
	}
}

// text is everything printed so far, without colours and cursor movement.
func (r *term) text() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return ansi.ReplaceAllString(partialANSI.ReplaceAllString(string(r.raw), ""), "")
}

func (r *term) fatalf(format string, args ...any) {
	r.t.Helper()
	out := r.text()
	for _, s := range r.secret {
		out = strings.ReplaceAll(out, s, "[hidden]")
	}
	r.t.Fatalf("%s: %s\noutput:\n%s", r.cmd, fmt.Sprintf(format, args...), out)
}

// expect waits for text after whatever was matched last.
func (r *term) expect(want string) {
	r.t.Helper()
	r.expectAny(want)
}

// expectAny waits for one of several texts and returns the index of the one that came.
func (r *term) expectAny(want ...string) int {
	r.t.Helper()
	deadline := time.Now().Add(time.Minute)
	for {
		exited := false
		select {
		case <-r.done:
			exited = true
		default:
		}
		text := r.text()
		for i, w := range want {
			if at := strings.Index(text[r.pos:], w); at >= 0 {
				r.pos += at + len(w)
				return i
			}
		}
		if exited || time.Now().After(deadline) {
			r.fatalf("didn't print %q", want)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func (r *term) send(keys string) {
	r.t.Helper()
	// A prompt appears just before it starts reading keys.
	time.Sleep(150 * time.Millisecond)
	if _, err := r.tty.WriteString(keys); err != nil {
		r.fatalf("typing: %v", err)
	}
}

// exit waits for bb to finish and checks its exit code.
func (r *term) exit(code int) string {
	r.t.Helper()
	select {
	case <-r.done:
	case <-time.After(5 * time.Minute):
		r.fatalf("still running after 5 minutes")
	}
	if r.code != code {
		r.fatalf("exit code %d, want %d", r.code, code)
	}
	return r.text()
}

// input answers a text prompt, checking its default; an empty answer accepts that.
func (r *term) input(message, def, answer string) {
	r.t.Helper()
	if def != "" {
		message += " (" + def + ")"
	}
	r.expect("? " + message + " ")
	r.send(answer + keyEnter)
}

// password answers a hidden prompt and checks that the answer isn't shown.
func (r *term) password(message, answer string) {
	r.t.Helper()
	r.expect("? " + message)
	r.send(answer)
	time.Sleep(300 * time.Millisecond)
	if strings.Contains(r.text(), answer) {
		r.secret = append(r.secret, answer)
		r.fatalf("the answer to %q is visible", message)
	}
	r.send(keyEnter)
}

// confirm answers a yes/no prompt, checking its default.
func (r *term) confirm(message string, def, answer bool) {
	r.t.Helper()
	hint := "(y/N)"
	if def {
		hint = "(Y/n)"
	}
	r.expect("? " + message + " " + hint)
	if answer {
		r.send("y" + keyEnter)
	} else {
		r.send("n" + keyEnter)
	}
}

// choose picks an option from a list, checking which one is selected at first
// (unless def is ""), and returns the options offered.
func (r *term) choose(message, def, option string) []string {
	r.t.Helper()
	options := r.menu(message, def)
	for range options {
		if r.focused("> ", "") == option {
			r.send(keyEnter)
			r.expect("? " + message + " " + option + "\n")
			return options
		}
		r.down("> ")
	}
	r.fatalf("%q isn't in the list %q", option, options)
	return nil
}

// search picks the first option left after typing filter.
func (r *term) search(message, filter string) {
	r.t.Helper()
	r.expect("? " + message + "  ")
	r.send(filter)
	r.expect("? " + message + " " + filter + "  ")
	r.expect("> ")
	r.send(keyEnter)
}

// menu waits for a list and returns its options.
func (r *term) menu(message, def string) []string {
	r.t.Helper()
	r.expect("? " + message + "  [Use arrows to move, type to filter]\n")
	start := r.pos
	// The cursor's position is asked for after the last option.
	time.Sleep(300 * time.Millisecond)
	var options []string
	first := ""
	for _, line := range strings.Split(strings.TrimRight(r.text()[start:], "\n"), "\n") {
		if strings.HasPrefix(line, "> ") {
			first = line[2:]
		}
		options = append(options, line[min(2, len(line)):])
	}
	if def != "" && first != def {
		r.fatalf("%q starts at %q, want %q", message, first, def)
	}
	return options
}

// pick ticks options in a list that allows several.
func (r *term) pick(message string, want ...string) {
	r.t.Helper()
	r.expect("? " + message + "  [Use arrows to move, space to select, <right> to all, <left> to none, type to filter]\n")
	time.Sleep(300 * time.Millisecond)
	for _, w := range want {
		for i := 0; r.focused("> [ ]  ", "> [x]  ") != w; i++ {
			if i > 50 {
				r.fatalf("%q isn't in the list", w)
			}
			r.down("> [")
		}
		r.pos = len(r.text())
		r.send(" ")
		r.expect("> [x]  " + w + "\n")
	}
	r.send(keyEnter)
	r.expect("? " + message + " " + strings.Join(want, ", ") + "\n")
}

// focused is the option the cursor is on, from the last time the list was drawn.
func (r *term) focused(markers ...string) string {
	lines := strings.Split(r.text(), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		for _, m := range markers {
			if m != "" && strings.HasPrefix(lines[i], m) {
				return strings.TrimPrefix(lines[i], m)
			}
		}
	}
	return ""
}

func (r *term) down(marker string) {
	r.t.Helper()
	r.pos = len(r.text())
	r.send(keyDown)
	r.expect("\n" + marker)
	time.Sleep(100 * time.Millisecond) // let the rest of the list arrive
}

// editor stands in for the user's editor: it keeps what it was opened with and
// saves the text set by write.
type editor struct{ dir string }

func (e *env) useEditor(t *testing.T) editor {
	t.Helper()
	ed := editor{t.TempDir()}
	script := fmt.Sprintf("cp \"$1\" '%[1]s/opened' && cp '%[1]s/write' \"$1\"\n", ed.dir)
	if err := os.WriteFile(filepath.Join(ed.dir, "editor.sh"), []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	e.vars = append(e.vars, "BB_EDITOR=sh "+filepath.Join(ed.dir, "editor.sh"))
	return ed
}

func (ed editor) write(t *testing.T, text string) {
	t.Helper()
	_ = os.Remove(filepath.Join(ed.dir, "opened"))
	if err := os.WriteFile(filepath.Join(ed.dir, "write"), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

// opened checks what the editor was opened with.
func (ed editor) opened(t *testing.T, want string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(ed.dir, "opened"))
	if errors.Is(err, os.ErrNotExist) {
		t.Fatal("the editor wasn't opened")
	}
	if got := strings.TrimSpace(string(b)); got != want {
		t.Errorf("the editor was opened with %q, want %q", got, want)
	}
}
