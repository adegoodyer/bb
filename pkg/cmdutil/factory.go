// Package cmdutil holds what commands share: the factory and error types.
package cmdutil

import (
	"net/http"

	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/internal/git"
	"github.com/adegoodyer/bb/pkg/iostreams"
)

type Prompter interface {
	Select(prompt, defaultValue string, options []string) (int, error)
	MultiSelect(prompt string, defaultValues, options []string) ([]int, error)
	Input(prompt, defaultValue string) (string, error)
	Password(prompt string) (string, error)
	Confirm(prompt string, defaultValue bool) (bool, error)
}

type Browser interface {
	Browse(url string) error
}

type Factory struct {
	IOStreams *iostreams.IOStreams
	Prompter  Prompter
	Browser   Browser
	GitClient *git.Client
	Config    func() (*config.Config, error)

	// HttpClient sends the credentials of the account for workspace: the one the
	// command acts on, or "" for requests about the active account itself. Use one
	// client for the whole command, so "me" is the same person throughout.
	HttpClient func(workspace string) (*http.Client, error)
	// PlainHttpClient sends no credentials (used to verify new ones).
	PlainHttpClient func() *http.Client

	// RepoOverride is set from -R/--repo by commands that call EnableRepoOverride.
	RepoOverride string

	// Executable is the path git should call for `bb auth git-credential`.
	Executable func() string

	Version string
	Date    string
}

// BaseRepo resolves the repository a command acts on: -R, BB_REPO, then git remotes.
func (f *Factory) BaseRepo() (bbrepo.Repo, error) {
	return ResolveBaseRepo(f)
}
