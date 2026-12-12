package cmdutil

import (
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/pkg/iostreams"
)

// EditorCommand picks BB_EDITOR, the editor config key, GIT_EDITOR, VISUAL, EDITOR, then nano.
func EditorCommand(cfg *config.Config) string {
	if v := os.Getenv("BB_EDITOR"); v != "" {
		return v
	}
	if cfg != nil {
		if v := cfg.Get("editor"); v != "" {
			return v
		}
	}
	for _, k := range []string{"GIT_EDITOR", "VISUAL", "EDITOR"} {
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	if runtime.GOOS == "windows" {
		return "notepad"
	}
	return "nano"
}

// EditText opens initial in the editor and returns the saved text.
func EditText(ios *iostreams.IOStreams, editor, initial string) (string, error) {
	f, err := os.CreateTemp("", "bb-*.md")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	if _, err := f.WriteString(initial); err != nil {
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		args := append(strings.Fields(editor), f.Name())
		cmd = exec.Command(args[0], args[1:]...)
	} else {
		cmd = exec.Command("sh", "-c", editor+` "$1"`, "--", f.Name())
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = ios.In, ios.Out, ios.ErrOut
	if err := cmd.Run(); err != nil {
		return "", err
	}
	b, err := os.ReadFile(f.Name())
	return string(b), err
}
