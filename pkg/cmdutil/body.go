package cmdutil

import (
	"io"
	"os"
)

// ReadFile reads path, or stdin when path is "-" (for --body-file).
func ReadFile(path string, stdin io.Reader) (string, error) {
	var b []byte
	var err error
	if path == "-" {
		b, err = io.ReadAll(stdin)
	} else {
		b, err = os.ReadFile(path)
	}
	return string(b), err
}
