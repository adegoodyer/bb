package cmdutil

import (
	"os"
	"os/exec"
	"path/filepath"
)

// ExecutableName is how git config should refer to the bb binary at self: the
// bare name "bb" when that resolves on PATH to this same binary (portable across
// reinstalls, as gh does), otherwise the absolute path, e.g. when PATH's bb is babashka.
func ExecutableName(self string) string {
	onPath, err := exec.LookPath("bb")
	if err != nil {
		return self
	}
	a, errA := os.Stat(resolve(onPath))
	b, errB := os.Stat(resolve(self))
	if errA == nil && errB == nil && os.SameFile(a, b) {
		return "bb"
	}
	return self
}

func resolve(p string) string {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return p
}
