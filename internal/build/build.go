// Package build holds values set at link time.
package build

import (
	"runtime/debug"
	"strings"
)

var (
	Version = "dev"
	Date    = ""
)

func init() {
	// `go install module@version` doesn't set Version via ldflags, but Go records the
	// module version in the binary; use it so `bb --version` is right either way.
	if Version != "dev" {
		return
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		if v := info.Main.Version; v != "" && v != "(devel)" {
			Version = strings.TrimPrefix(v, "v")
		}
	}
}
