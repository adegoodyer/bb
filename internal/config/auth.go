package config

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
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

// hostEntry is bitbucket.org's entry in hosts.yml.
type hostEntry struct {
	Active   string     `yaml:"active,omitempty"` // id of the account in use
	Accounts []*account `yaml:"accounts,omitempty"`

	// v0.9.0 and earlier kept a single account here; see upgrade.
	User  string `yaml:"user,omitempty"`
	Email string `yaml:"email,omitempty"`
	Token string `yaml:"token,omitempty"`
}

type account struct {
	User             string `yaml:"user,omitempty"`
	Email            string `yaml:"email,omitempty"`
	Token            string `yaml:"token,omitempty"` // only when not in the keyring
	DefaultWorkspace string `yaml:"default_workspace,omitempty"`
	// Workspaces the account belongs to, as of the last login or `bb auth status`.
	Workspaces []string `yaml:"workspaces,omitempty,flow"`
	// KeyringUser is set for accounts stored by v0.9.0 and earlier, whose
	// keyring entry is under the nickname.
	KeyringUser string `yaml:"keyring_user,omitempty"`
}

// id identifies an account by email: Bitbucket nicknames aren't unique, and one
// person's accounts often share one.
func (a *account) id() string {
	if a.Email != "" {
		return strings.ToLower(a.Email)
	}
	return a.User
}

func (a *account) keyringUser() string {
	if a.KeyringUser != "" {
		return a.KeyringUser
	}
	return a.id()
}

func (a *account) belongsTo(workspace string) bool {
	return strings.EqualFold(a.DefaultWorkspace, workspace) ||
		slices.ContainsFunc(a.Workspaces, func(ws string) bool { return strings.EqualFold(ws, workspace) })
}

// Account describes a stored login.
type Account struct {
	User   string
	Email  string
	Active bool
}

// ID is what --user and the methods below take: the email, or the nickname
// when there isn't one.
func (a Account) ID() string {
	if a.Email != "" {
		return a.Email
	}
	return a.User
}

func (a Account) String() string {
	if a.Email == "" {
		return a.User
	}
	return fmt.Sprintf("%s (%s)", a.User, a.Email)
}

// AccountNotFoundError is returned when no stored account has that email or nickname.
type AccountNotFoundError struct{ Name string }

func (e *AccountNotFoundError) Error() string {
	return fmt.Sprintf("not logged in to %s account %s", Host, e.Name)
}

// upgrade turns the single account of v0.9.0 and earlier into a list of one, and
// gives a lone account the default workspace that used to be in config.yml.
func (c *Config) upgrade() {
	h := c.hosts[Host]
	if h == nil {
		return
	}
	if h.User != "" || h.Email != "" {
		a := &account{User: h.User, Email: h.Email, Token: h.Token}
		if a.Token == "" {
			a.KeyringUser = h.User
		}
		if len(h.Accounts) == 0 {
			h.Accounts, h.Active = []*account{a}, a.id()
		}
		h.User, h.Email, h.Token = "", "", ""
	}
	if len(h.Accounts) == 1 && h.Accounts[0].DefaultWorkspace == "" {
		h.Accounts[0].DefaultWorkspace = c.values[defaultWorkspaceKey]
		delete(c.values, defaultWorkspaceKey)
	}
}

func (c *Config) active() *account {
	h := c.hosts[Host]
	if h == nil {
		return nil
	}
	for _, a := range h.Accounts {
		if a.id() == h.Active {
			return a
		}
	}
	return nil
}

// find looks an account up by email, then by nickname.
func (c *Config) find(name string) (*account, error) {
	var byUser []*account
	if h := c.hosts[Host]; h != nil {
		for _, a := range h.Accounts {
			if strings.EqualFold(a.Email, name) && name != "" {
				return a, nil
			}
			if a.User == name {
				byUser = append(byUser, a)
			}
		}
	}
	switch len(byUser) {
	case 0:
		return nil, &AccountNotFoundError{Name: name}
	case 1:
		return byUser[0], nil
	}
	emails := make([]string, len(byUser))
	for i, a := range byUser {
		emails[i] = a.Email
	}
	return nil, fmt.Errorf("more than one account is called %s; use its email instead: %s", name, strings.Join(emails, ", "))
}

func (c *Config) export(a *account) Account {
	return Account{User: a.User, Email: a.Email, Active: a == c.active()}
}

// Accounts lists the stored logins, oldest first.
func (c *Config) Accounts() []Account {
	h := c.hosts[Host]
	if h == nil {
		return nil
	}
	out := make([]Account, len(h.Accounts))
	for i, a := range h.Accounts {
		out[i] = c.export(a)
	}
	return out
}

// FindAccount looks a stored login up by email or nickname.
func (c *Config) FindAccount(name string) (Account, error) {
	a, err := c.find(name)
	if err != nil {
		return Account{}, err
	}
	return c.export(a), nil
}

// User is the active account's nickname, or "" when not logged in.
func (c *Config) User() string {
	if a := c.active(); a != nil {
		return a.User
	}
	return ""
}

// Credentials resolve BB_TOKEN/BB_EMAIL first, then the active account.
func (c *Config) Credentials() (Credentials, error) {
	if t := os.Getenv("BB_TOKEN"); t != "" {
		return Credentials{Email: os.Getenv("BB_EMAIL"), Token: t, Source: SourceEnv}, nil
	}
	a := c.active()
	if a == nil {
		return Credentials{}, ErrNotLoggedIn
	}
	return c.stored(a)
}

// CredentialsForWorkspace resolves BB_TOKEN/BB_EMAIL first, then an account that
// belongs to workspace, preferring the active one. The active account is also
// used when none does, or when workspace is "".
func (c *Config) CredentialsForWorkspace(workspace string) (Credentials, error) {
	active := c.active()
	if os.Getenv("BB_TOKEN") != "" || active == nil || workspace == "" || active.belongsTo(workspace) {
		return c.Credentials()
	}
	for _, a := range c.hosts[Host].Accounts {
		if !a.belongsTo(workspace) {
			continue
		}
		creds, err := c.stored(a)
		if errors.Is(err, ErrNotLoggedIn) {
			return creds, fmt.Errorf("no token found for %s account %s, which bb uses for the %s workspace\nto log in to it again, run: bb auth login", Host, c.export(a), workspace)
		}
		return creds, err
	}
	return c.Credentials()
}

// SaveWorkspaces records the workspaces a stored account belongs to. It starts
// from the files as they are now, so a change made by another bb process since
// this one started isn't lost.
func (c *Config) SaveWorkspaces(name string, workspaces []string) error {
	fresh, err := Load(c.dir, c.keyring)
	if err != nil {
		return err
	}
	a, err := fresh.find(name)
	if err != nil {
		return err
	}
	if !slices.Equal(a.Workspaces, workspaces) {
		a.Workspaces = workspaces
		if err := fresh.Write(); err != nil {
			return err
		}
	}
	c.values, c.hosts = fresh.values, fresh.hosts
	return nil
}

// CredentialsFor returns a stored account's credentials, ignoring BB_TOKEN.
func (c *Config) CredentialsFor(name string) (Credentials, error) {
	a, err := c.find(name)
	if err != nil {
		return Credentials{}, err
	}
	return c.stored(a)
}

// stored reads an account's token from hosts.yml if it's there, else the keyring.
func (c *Config) stored(a *account) (Credentials, error) {
	if a.Token != "" {
		return Credentials{Email: a.Email, Token: a.Token, Source: c.HostsPath()}, nil
	}
	t, err := c.keyring.Get(keyringService, a.keyringUser())
	if err != nil || t == "" {
		return Credentials{}, ErrNotLoggedIn
	}
	return Credentials{Email: a.Email, Token: t, Source: SourceKeyring}, nil
}

// Login stores the account and makes it active, replacing an earlier login with
// the same email. The token goes to the keyring unless insecure is set or the
// keyring fails. It reports whether the token ended up in plain text.
func (c *Config) Login(user, email, token, gitProtocol string, insecure bool) (bool, error) {
	a := &account{User: user, Email: email}
	h := c.hosts[Host]
	if h == nil {
		h = &hostEntry{}
		c.hosts[Host] = h
	}
	i := slices.IndexFunc(h.Accounts, func(old *account) bool { return old.id() == a.id() })
	if i < 0 {
		h.Accounts = append(h.Accounts, a)
	} else {
		old := h.Accounts[i]
		a.DefaultWorkspace, a.Workspaces = old.DefaultWorkspace, old.Workspaces
		_ = c.keyring.Delete(keyringService, old.keyringUser())
		h.Accounts[i] = a
	}
	plain := insecure
	if !insecure {
		if err := c.keyring.Set(keyringService, a.keyringUser(), token); err != nil {
			plain = true
		}
	}
	if plain {
		a.Token = token
	}
	h.Active = a.id()
	c.upgrade()
	if gitProtocol != "" {
		c.values["git_protocol"] = gitProtocol
	}
	return plain, c.Write()
}

// Switch makes a stored account the active one.
func (c *Config) Switch(name string) error {
	a, err := c.find(name)
	if err != nil {
		return err
	}
	c.hosts[Host].Active = a.id()
	return c.Write()
}

// Logout removes a stored account and its keyring entry. If it was the active
// one, the oldest remaining account takes over.
func (c *Config) Logout(name string) error {
	a, err := c.find(name)
	if err != nil {
		return err
	}
	h := c.hosts[Host]
	wasActive := a == c.active()
	_ = c.keyring.Delete(keyringService, a.keyringUser())
	h.Accounts = slices.DeleteFunc(h.Accounts, func(other *account) bool { return other == a })
	if len(h.Accounts) == 0 {
		delete(c.hosts, Host)
	} else if wasActive {
		h.Active = h.Accounts[0].id()
	}
	return c.Write()
}
