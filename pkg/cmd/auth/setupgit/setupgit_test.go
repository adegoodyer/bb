package setupgit_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
)

func TestSetupGit(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	dir := t.TempDir()
	cmdtest.Git(t, dir, "config", "--global", "credential.https://bitbucket.org.helper", "old-helper")

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth setup-git"); err != nil {
		t.Fatal(err)
	}
	got := helpers(t)
	want := "\n!/usr/local/bin/bb auth git-credential\n"
	if got != want {
		t.Errorf("helpers = %q, want %q", got, want)
	}
}

func TestSetupGitQuotesPathWithSpaces(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	e.Factory.Executable = func() string { return "/home/mona/my tools/bb" }

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth setup-git"); err != nil {
		t.Fatal(err)
	}
	got := helpers(t)
	if want := "\n!'/home/mona/my tools/bb' auth git-credential\n"; got != want {
		t.Errorf("helpers = %q, want %q", got, want)
	}
}

func TestSetupGitNotLoggedIn(t *testing.T) {
	e := cmdtest.New(t)
	err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth setup-git")
	want := "You are not logged into Bitbucket. To log in, run: bb auth login"
	if err == nil || err.Error() != want {
		t.Errorf("err = %v", err)
	}
}

// With the path, git-credential can pick the account for the repository's workspace.
func TestSetupGitAsksForPath(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	for range 2 { // running it again must not add a second value
		if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth setup-git"); err != nil {
			t.Fatal(err)
		}
	}
	out, err := exec.Command("git", "config", "--global", "--get-all", "credential.https://bitbucket.org.useHttpPath").Output()
	if err != nil || string(out) != "true\n" {
		t.Errorf("useHttpPath = %q, %v", out, err)
	}
}

// helpers returns the raw (untrimmed) list of bitbucket.org credential helpers.
func helpers(t *testing.T) string {
	t.Helper()
	out, err := exec.Command("git", "config", "--global", "--get-all", "credential.https://bitbucket.org.helper").Output()
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// fakeExecutable writes an executable file named bb in a new directory.
func fakeExecutable(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "bb")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// prependPath puts dir first on PATH, keeping git findable.
func prependPath(t *testing.T, dir string) {
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestSetupGitUsesBareNameWhenBBOnPathIsThisBinary(t *testing.T) {
	t.Run("same file", func(t *testing.T) {
		e := cmdtest.New(t)
		e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
		self := fakeExecutable(t)
		prependPath(t, filepath.Dir(self))
		e.SelfPath = self

		if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth setup-git"); err != nil {
			t.Fatal(err)
		}
		if got, want := helpers(t), "\n!bb auth git-credential\n"; got != want {
			t.Errorf("helpers = %q, want %q", got, want)
		}
	})
	t.Run("symlink on PATH", func(t *testing.T) {
		e := cmdtest.New(t)
		e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
		self := fakeExecutable(t)
		binDir := t.TempDir()
		if err := os.Symlink(self, filepath.Join(binDir, "bb")); err != nil {
			t.Fatal(err)
		}
		prependPath(t, binDir)
		e.SelfPath = self

		if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth setup-git"); err != nil {
			t.Fatal(err)
		}
		if got, want := helpers(t), "\n!bb auth git-credential\n"; got != want {
			t.Errorf("helpers = %q, want %q", got, want)
		}
	})
}

func TestSetupGitUsesFullPathWhenBBOnPathIsAnotherProgram(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	babashka := fakeExecutable(t)
	prependPath(t, filepath.Dir(babashka))
	e.SelfPath = fakeExecutable(t)

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth setup-git"); err != nil {
		t.Fatal(err)
	}
	if got, want := helpers(t), "\n!"+e.SelfPath+" auth git-credential\n"; got != want {
		t.Errorf("helpers = %q, want %q", got, want)
	}
}
