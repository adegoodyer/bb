// Package factory builds the production Factory.
package factory

import (
	"net/http"
	"os"
	"sync"

	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/iostreams"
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
		Config:    loadConfig,
		Version:   version,
		Date:      date,
	}
	f.PlainHttpClient = func() *http.Client {
		return &http.Client{Transport: &bitbucket.AuthTransport{UserAgent: ua}}
	}
	f.HttpClient = func() (*http.Client, error) {
		cfg, err := loadConfig()
		if err != nil {
			return nil, err
		}
		creds, err := cfg.Credentials()
		if err != nil {
			return nil, err
		}
		return &http.Client{Transport: &bitbucket.AuthTransport{Email: creds.Email, Token: creds.Token, UserAgent: ua}}, nil
	}
	return f
}
