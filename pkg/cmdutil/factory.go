// Package cmdutil holds what commands share: the factory and error types.
package cmdutil

import (
	"net/http"

	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/pkg/iostreams"
)

type Prompter interface {
	Select(prompt, defaultValue string, options []string) (int, error)
	Input(prompt, defaultValue string) (string, error)
	Password(prompt string) (string, error)
	Confirm(prompt string, defaultValue bool) (bool, error)
}

type Factory struct {
	IOStreams *iostreams.IOStreams
	Prompter  Prompter
	Config    func() (*config.Config, error)

	// HttpClient sends the stored credentials.
	HttpClient func() (*http.Client, error)
	// PlainHttpClient sends no credentials (used to verify new ones).
	PlainHttpClient func() *http.Client

	Version string
	Date    string
}
