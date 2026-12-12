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
	ConfigDir string
}

// New returns a non-TTY environment with no stored login. BB_* env vars are cleared.
func New(t *testing.T) *Env {
	t.Helper()
	for _, k := range []string{"BB_TOKEN", "BB_EMAIL", "BB_REPO", "BB_WORKSPACE", "BB_CONFIG_DIR", "NO_COLOR"} {
		t.Setenv(k, "")
	}
	ios, in, out, errOut := iostreams.Test()
	reg := &httpmock.Registry{}
	t.Cleanup(func() { reg.Verify(t) })
	e := &Env{
		IO: ios, Stdin: in, Stdout: out, Stderr: errOut,
		HTTP:      reg,
		Keyring:   &config.MemoryKeyring{},
		Prompter:  prompter.NewMock(t),
		ConfigDir: t.TempDir(),
	}
	e.Factory = &cmdutil.Factory{
		IOStreams: ios,
		Prompter:  e.Prompter,
		Config:    func() (*config.Config, error) { return config.Load(e.ConfigDir, e.Keyring) },
		HttpClient: func() (*http.Client, error) {
			cfg, err := config.Load(e.ConfigDir, e.Keyring)
			if err != nil {
				return nil, err
			}
			creds, err := cfg.Credentials()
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

// Run executes cmd with a shell-like argument string (split on spaces).
func Run(cmd *cobra.Command, args string) error {
	var argv []string
	if args != "" {
		argv = strings.Fields(args)
	}
	cmd.SetArgs(argv)
	return cmd.Execute()
}
