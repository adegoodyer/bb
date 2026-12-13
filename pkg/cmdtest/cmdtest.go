// Package cmdtest builds a Factory backed by buffers, an HTTP stub registry
// and a temporary config dir, for testing commands at the command seam.
package cmdtest

import (
	"bytes"
	"net/http"
	"strings"
	"testing"

	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/internal/git"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/httpmock"
	"github.com/adegoodyer/bb/pkg/iostreams"
	"github.com/cli/go-gh/v2/pkg/prompter"
	"github.com/spf13/cobra"
)

type Env struct {
	Factory   *cmdutil.Factory
	IO        *iostreams.IOStreams
	Stdin     *bytes.Buffer
	Stdout    *bytes.Buffer
	Stderr    *bytes.Buffer
	HTTP      *httpmock.Registry
	Keyring   *config.MemoryKeyring
	Prompter  *prompter.PrompterMock
	Browser   *BrowserStub
	ConfigDir string
	// SelfPath stands in for the running bb binary's path.
	SelfPath string
}

// BrowserStub records the URLs a command opens.
type BrowserStub struct{ URLs []string }

func (b *BrowserStub) Browse(url string) error {
	b.URLs = append(b.URLs, url)
	return nil
}

// New returns a non-TTY environment with no stored login. BB_* env vars are cleared.
func New(t *testing.T) *Env {
	t.Helper()
	for _, k := range []string{"BB_TOKEN", "BB_EMAIL", "BB_REPO", "BB_WORKSPACE", "BB_CONFIG_DIR", "BB_BROWSER", "BB_PAGER", "PAGER", "BB_EDITOR", "GIT_EDITOR", "VISUAL", "EDITOR", "NO_COLOR"} {
		t.Setenv(k, "")
	}
	isolateGit(t)
	ios, in, out, errOut := iostreams.Test()
	reg := &httpmock.Registry{}
	t.Cleanup(func() { reg.Verify(t) })
	e := &Env{
		IO: ios, Stdin: in, Stdout: out, Stderr: errOut,
		HTTP:      reg,
		Keyring:   &config.MemoryKeyring{},
		Prompter:  prompter.NewMock(t),
		Browser:   &BrowserStub{},
		ConfigDir: t.TempDir(),
		SelfPath:  "/usr/local/bin/bb",
	}
	e.Factory = &cmdutil.Factory{
		IOStreams:  ios,
		Prompter:   e.Prompter,
		Browser:    e.Browser,
		GitClient:  &git.Client{Stdin: in, Stdout: errOut, Stderr: errOut},
		Executable: func() string { return cmdutil.ExecutableName(e.SelfPath) },
		Config:     func() (*config.Config, error) { return config.Load(e.ConfigDir, e.Keyring) },
		HttpClient: func(workspace string) (*http.Client, error) {
			cfg, err := config.Load(e.ConfigDir, e.Keyring)
			if err != nil {
				return nil, err
			}
			creds, err := cfg.CredentialsForWorkspace(workspace)
			if err != nil {
				return nil, err
			}
			return &http.Client{Transport: &bitbucket.AuthTransport{Base: reg, Email: creds.Email, Token: creds.Token}}, nil
		},
		PlainHttpClient: func() *http.Client { return reg.Client() },
		Version:         "1.2.3",
		Date:            "2026-12-01",
	}
	return e
}

// TTY marks stdin, stdout and stderr as terminals.
func (e *Env) TTY() *Env {
	e.IO.SetStdinTTY(true)
	e.IO.SetStdoutTTY(true)
	e.IO.SetStderrTTY(true)
	return e
}

// Login stores an account the way `bb auth login` would.
func (e *Env) Login(t *testing.T, user, email, token string) {
	t.Helper()
	cfg, err := config.Load(e.ConfigDir, e.Keyring)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cfg.Login(user, email, token, "https", false); err != nil {
		t.Fatal(err)
	}
}

// RunArgs executes cmd with exact arguments (for values containing spaces).
func RunArgs(cmd *cobra.Command, args ...string) error {
	cmd.SetArgs(args)
	return cmd.Execute()
}

// Run executes cmd with a shell-like argument string (split on spaces).
func Run(cmd *cobra.Command, args string) error {
	var argv []string
	if args != "" {
		argv = strings.Fields(args)
	}
	cmd.SetArgs(argv)
	return cmd.Execute()
}
