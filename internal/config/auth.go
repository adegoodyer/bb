package config

import (
	"errors"
	"os"
)

// Token sources reported by `bb auth status`.
const (
	SourceEnv     = "BB_TOKEN"
	SourceKeyring = "keyring"
)

// Credentials are what the HTTP client sends: Basic when Email is set, Bearer otherwise.
type Credentials struct {
	Email  string
	Token  string
	Source string
}

var ErrNotLoggedIn = errors.New("not logged in")

// User is the logged-in account's nickname, or "" when not logged in.
func (c *Config) User() string {
	if h := c.hosts[Host]; h != nil {
		return h.User
	}
	return ""
}

// Credentials resolve BB_TOKEN/BB_EMAIL first, then the keyring, then hosts.yml.
func (c *Config) Credentials() (Credentials, error) {
	if t := os.Getenv("BB_TOKEN"); t != "" {
		return Credentials{Email: os.Getenv("BB_EMAIL"), Token: t, Source: SourceEnv}, nil
	}
	h := c.hosts[Host]
	if h == nil {
		return Credentials{}, ErrNotLoggedIn
	}
	if h.Token != "" {
		return Credentials{Email: h.Email, Token: h.Token, Source: c.HostsPath()}, nil
	}
	t, err := c.keyring.Get(keyringService, h.User)
	if err != nil || t == "" {
		return Credentials{}, ErrNotLoggedIn
	}
	return Credentials{Email: h.Email, Token: t, Source: SourceKeyring}, nil
}

// Login stores the account; the token goes to the keyring unless insecure is set
// or the keyring fails. It reports whether the token ended up in plain text.
func (c *Config) Login(user, email, token, gitProtocol string, insecure bool) (bool, error) {
	_ = c.Logout()
	h := &hostEntry{User: user, Email: email, GitProtocol: gitProtocol}
	plain := insecure
	if !insecure {
		if err := c.keyring.Set(keyringService, user, token); err != nil {
			plain = true
		}
	}
	if plain {
		h.Token = token
	}
	c.hosts[Host] = h
	if gitProtocol != "" {
		c.values["git_protocol"] = gitProtocol
	}
	return plain, c.Write()
}

// Logout removes the stored account and its keyring entry.
func (c *Config) Logout() error {
	h := c.hosts[Host]
	if h == nil {
		return ErrNotLoggedIn
	}
	_ = c.keyring.Delete(keyringService, h.User)
	delete(c.hosts, Host)
	return c.Write()
}
