// Package bbrepo identifies a Bitbucket repository as workspace/slug.
package bbrepo

import (
	"fmt"
	"net/url"
	"strings"
)

type Repo struct {
	Workspace string
	Name      string
}

func New(workspace, name string) Repo { return Repo{Workspace: workspace, Name: name} }

func (r Repo) FullName() string { return r.Workspace + "/" + r.Name }

func (r Repo) Equal(o Repo) bool {
	return strings.EqualFold(r.Workspace, o.Workspace) && strings.EqualFold(r.Name, o.Name)
}

// URL is the repository's web page.
func (r Repo) URL() string { return "https://bitbucket.org/" + r.FullName() }

// CloneURL is the git URL for protocol "ssh" or "https".
func (r Repo) CloneURL(protocol string) string {
	if protocol == "ssh" {
		return fmt.Sprintf("git@bitbucket.org:%s.git", r.FullName())
	}
	return fmt.Sprintf("https://bitbucket.org/%s.git", r.FullName())
}

// FromFullName parses "workspace/repo", a bare "repo" (using defaultWorkspace),
// or a bitbucket.org URL.
func FromFullName(s, defaultWorkspace string) (Repo, error) {
	if IsURL(s) {
		u, err := ParseURL(s)
		if err != nil {
			return Repo{}, err
		}
		return FromURL(u)
	}
	parts := strings.Split(s, "/")
	switch {
	case len(parts) == 2 && parts[0] != "" && parts[1] != "":
		return New(parts[0], parts[1]), nil
	case len(parts) == 1 && parts[0] != "":
		if defaultWorkspace == "" {
			return Repo{}, fmt.Errorf("%q has no workspace and no default workspace is set; use WORKSPACE/REPO or set BB_WORKSPACE", s)
		}
		return New(defaultWorkspace, parts[0]), nil
	}
	return Repo{}, fmt.Errorf("expected the \"[WORKSPACE/]REPO\" format, got %q", s)
}

// IsURL reports whether s looks like a URL or scp-style git address.
func IsURL(s string) bool {
	return strings.Contains(s, "://") || strings.HasPrefix(s, "git@")
}

// ParseURL parses a git URL, turning scp-style "git@host:path" into ssh://git@host/path.
func ParseURL(raw string) (*url.URL, error) {
	if !strings.Contains(raw, "://") {
		if at := strings.Index(raw, "@"); at >= 0 {
			if colon := strings.Index(raw[at:], ":"); colon > 0 {
				raw = "ssh://" + raw[:at+colon] + "/" + raw[at+colon+1:]
			}
		}
	}
	return url.Parse(raw)
}

// IsBitbucketHost covers bitbucket.org and altssh.bitbucket.org (SSH over 443).
func IsBitbucketHost(host string) bool {
	host = strings.ToLower(host)
	return host == "bitbucket.org" || host == "www.bitbucket.org" || host == "altssh.bitbucket.org"
}

// FromURL extracts workspace/repo from a bitbucket.org URL.
func FromURL(u *url.URL) (Repo, error) {
	if !IsBitbucketHost(u.Hostname()) {
		return Repo{}, fmt.Errorf("%s is not a Bitbucket Cloud URL", u.Host)
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		return Repo{}, fmt.Errorf("invalid Bitbucket repository URL: %s", u)
	}
	return New(parts[0], strings.TrimSuffix(parts[1], ".git")), nil
}
