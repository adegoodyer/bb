// Package git runs the git executable.
package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"sort"
	"strings"
)

type Client struct {
	// Dir is the working directory; "" means the process's current directory.
	Dir    string
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
}

type Remote struct {
	Name     string
	FetchURL string
	PushURL  string
	// RawURL is remote.<name>.url before url.<base>.insteadOf rewriting.
	RawURL string
	// Resolved is the remote.<name>.bb-resolved value ("base" when set as default).
	Resolved string
}

var ErrNotARepo = errors.New("not a git repository")

// Error is a failed git command with its stderr.
type Error struct {
	Args   []string
	Stderr string
	Err    error
}

func (e *Error) Error() string {
	msg := strings.TrimSpace(e.Stderr)
	if msg == "" {
		msg = e.Err.Error()
	}
	return fmt.Sprintf("failed to run git: %s", msg)
}

func (e *Error) Unwrap() error { return e.Err }

func (c *Client) cmd(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = c.Dir
	return cmd
}

// output runs git and returns stdout.
func (c *Client) output(ctx context.Context, args ...string) (string, error) {
	cmd := c.cmd(ctx, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		if strings.Contains(stderr.String(), "not a git repository") {
			return "", ErrNotARepo
		}
		return "", &Error{Args: args, Stderr: stderr.String(), Err: err}
	}
	return stdout.String(), nil
}

// run runs git with the client's stdio attached (for clone and fetch progress).
func (c *Client) run(ctx context.Context, args ...string) error {
	cmd := c.cmd(ctx, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = c.Stdin, c.Stdout, c.Stderr
	if err := cmd.Run(); err != nil {
		return &Error{Args: args, Err: err}
	}
	return nil
}

// Remotes lists remotes sorted by gh's priority: upstream, bitbucket, origin, then by name.
func (c *Client) Remotes(ctx context.Context) ([]Remote, error) {
	out, err := c.output(ctx, "remote", "-v")
	if err != nil {
		return nil, err
	}
	byName := map[string]*Remote{}
	var names []string
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		r, ok := byName[fields[0]]
		if !ok {
			r = &Remote{Name: fields[0]}
			byName[fields[0]] = r
			names = append(names, fields[0])
		}
		switch fields[2] {
		case "(fetch)":
			r.FetchURL = fields[1]
		case "(push)":
			r.PushURL = fields[1]
		}
	}
	raw, _ := c.output(ctx, "config", "--get-regexp", `^remote\..*\.url$`)
	for _, line := range strings.Split(strings.TrimSpace(raw), "\n") {
		key, val, ok := strings.Cut(line, " ")
		if !ok {
			continue
		}
		name := strings.TrimSuffix(strings.TrimPrefix(key, "remote."), ".url")
		if r, ok := byName[name]; ok {
			r.RawURL = val
		}
	}
	resolved, _ := c.output(ctx, "config", "--get-regexp", `^remote\..*\.bb-resolved$`)
	for _, line := range strings.Split(strings.TrimSpace(resolved), "\n") {
		key, val, ok := strings.Cut(line, " ")
		if !ok {
			continue
		}
		name := strings.TrimSuffix(strings.TrimPrefix(key, "remote."), ".bb-resolved")
		if r, ok := byName[name]; ok {
			r.Resolved = val
		}
	}
	remotes := make([]Remote, 0, len(names))
	for _, n := range names {
		remotes = append(remotes, *byName[n])
	}
	sort.SliceStable(remotes, func(i, j int) bool {
		pi, pj := priority(remotes[i].Name), priority(remotes[j].Name)
		if pi != pj {
			return pi < pj
		}
		return remotes[i].Name < remotes[j].Name
	})
	return remotes, nil
}

func priority(name string) int {
	switch name {
	case "upstream":
		return 0
	case "bitbucket":
		return 1
	case "origin":
		return 2
	}
	return 3
}

// CurrentBranch returns the checked-out branch name.
func (c *Client) CurrentBranch(ctx context.Context) (string, error) {
	out, err := c.output(ctx, "symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil {
		if errors.Is(err, ErrNotARepo) {
			return "", err
		}
		return "", errors.New("could not determine current branch: not on any branch")
	}
	return strings.TrimSpace(out), nil
}

func (c *Client) SetRemoteResolution(ctx context.Context, remote, value string) error {
	_, err := c.output(ctx, "config", "--local", "remote."+remote+".bb-resolved", value)
	return err
}

func (c *Client) UnsetRemoteResolution(ctx context.Context, remote string) error {
	_, err := c.output(ctx, "config", "--local", "--unset", "remote."+remote+".bb-resolved")
	return err
}

// Clone runs git clone, returning the target directory.
func (c *Client) Clone(ctx context.Context, cloneURL, dir string, extraArgs []string) (string, error) {
	args := append([]string{"clone"}, extraArgs...)
	args = append(args, cloneURL)
	if dir != "" {
		args = append(args, dir)
	} else {
		dir = strings.TrimSuffix(cloneURL[strings.LastIndexAny(cloneURL, "/:")+1:], ".git")
	}
	return dir, c.run(ctx, args...)
}

// AddRemote adds a remote in repoDir and fetches it.
func (c *Client) AddRemote(ctx context.Context, repoDir, name, remoteURL string) error {
	sub := &Client{Dir: repoDir, Stdin: c.Stdin, Stdout: c.Stdout, Stderr: c.Stderr}
	if _, err := sub.output(ctx, "remote", "add", name, remoteURL); err != nil {
		return err
	}
	return sub.run(ctx, "fetch", "--quiet", name)
}

// ReplaceGlobalConfig replaces all values of a value in the user's global git config.
func (c *Client) ReplaceGlobalConfig(ctx context.Context, key, value string) error {
	_, err := c.output(ctx, "config", "--global", "--replace-all", key, value)
	return err
}

func (c *Client) AddGlobalConfig(ctx context.Context, key, value string) error {
	_, err := c.output(ctx, "config", "--global", "--add", key, value)
	return err
}

// Run runs a git command with stdio attached (progress and messages go to the user).
func (c *Client) Run(ctx context.Context, args ...string) error { return c.run(ctx, args...) }

// Output runs a git command and returns its trimmed stdout.
func (c *Client) Output(ctx context.Context, args ...string) (string, error) {
	out, err := c.output(ctx, args...)
	return strings.TrimSpace(out), err
}

// HasLocalBranch reports whether refs/heads/<name> exists.
func (c *Client) HasLocalBranch(ctx context.Context, name string) bool {
	_, err := c.output(ctx, "rev-parse", "--verify", "--quiet", "refs/heads/"+name)
	return err == nil
}

func (c *Client) SetConfig(ctx context.Context, key, value string) error {
	_, err := c.output(ctx, "config", key, value)
	return err
}

func (c *Client) GetConfig(ctx context.Context, key string) string {
	out, _ := c.output(ctx, "config", "--get", key)
	return strings.TrimSpace(out)
}

// Commit is a subject and body from git log.
type Commit struct {
	Subject string
	Body    string
}

// Commits lists commits in rangeSpec (e.g. "origin/main..HEAD"), oldest first.
func (c *Client) Commits(ctx context.Context, rangeSpec string) ([]Commit, error) {
	out, err := c.output(ctx, "log", "--reverse", "--pretty=format:%s%x1f%b%x1e", rangeSpec)
	if err != nil {
		return nil, err
	}
	var commits []Commit
	for _, rec := range strings.Split(out, "\x1e") {
		rec = strings.TrimLeft(rec, "\n")
		if rec == "" {
			continue
		}
		subject, body, _ := strings.Cut(rec, "\x1f")
		commits = append(commits, Commit{Subject: subject, Body: strings.TrimSpace(body)})
	}
	return commits, nil
}

// Upstream returns the branch's tracking ref as "remote/branch", or "".
func (c *Client) Upstream(ctx context.Context, branch string) string {
	out, err := c.output(ctx, "rev-parse", "--abbrev-ref", "--symbolic-full-name", branch+"@{upstream}")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// RevParse resolves a ref to a commit hash, or "" if it doesn't exist.
func (c *Client) RevParse(ctx context.Context, ref string) string {
	out, err := c.output(ctx, "rev-parse", "--verify", "--quiet", ref)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}
