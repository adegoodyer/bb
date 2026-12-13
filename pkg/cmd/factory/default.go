// Package factory builds the production Factory.
package factory

import (
	"net/http"
	"os"
	"sync"

	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/internal/git"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/iostreams"
	"github.com/cli/go-gh/v2/pkg/browser"
	"github.com/cli/go-gh/v2/pkg/prompter"
)

func New(version, date string) *cmdutil.Factory {
	ios := iostreams.System()
	loadConfig := sync.OnceValues(func() (*config.Config, error) {
		return config.Load(config.Dir(), config.SystemKeyring{})
	})
	ua := "bb/" + version
	f := &cmdutil.Factory{
		IOStreams: ios,
		Prompter:  prompter.New(os.Stdin, os.Stdout, os.Stderr),
		GitClient: &git.Client{Stdin: os.Stdin, Stdout: ios.Out, Stderr: ios.ErrOut},
		Config:    loadConfig,
		Version:   version,
		Date:      date,
	}
	f.Browser = lazyBrowser{f}
	f.Executable = func() string {
		exe, err := os.Executable()
		if err != nil {
			return "bb"
		}
		return cmdutil.ExecutableName(exe)
	}
	f.PlainHttpClient = func() *http.Client {
		return &http.Client{Transport: &bitbucket.AuthTransport{UserAgent: ua}}
	}
	f.HttpClient = func(workspace string) (*http.Client, error) {
		cfg, err := loadConfig()
		if err != nil {
			return nil, err
		}
		creds, err := cfg.CredentialsForWorkspace(workspace)
		if err != nil {
			return nil, err
		}
		return &http.Client{Transport: &bitbucket.AuthTransport{Email: creds.Email, Token: creds.Token, UserAgent: ua}}, nil
	}
	return f
}

// lazyBrowser picks the launcher at use time: BB_BROWSER, then the browser config key,
// then go-gh's defaults ($BROWSER or the OS opener).
type lazyBrowser struct{ f *cmdutil.Factory }

func (b lazyBrowser) Browse(url string) error {
	launcher := os.Getenv("BB_BROWSER")
	if launcher == "" {
		if cfg, err := b.f.Config(); err == nil {
			launcher = cfg.Get("browser")
		}
	}
	return browser.New(launcher, b.f.IOStreams.Out, b.f.IOStreams.ErrOut).Browse(url)
}
