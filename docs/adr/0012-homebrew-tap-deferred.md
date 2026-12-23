# 0012 - Defer a Homebrew tap

- Status: accepted (2026-12-12)
- Recorded: 2026-12-23, from docs/design.md (Testing and release) and the git history

## Context

- Homebrew is a package manager for macOS and Linux and a tap is a separate repository holding a project's own formula (install recipe)
- A tap needs a `homebrew-tap` repository, a `brews:` block in `.goreleaser.yaml` and a token secret that goreleaser, the release tool, can use to push the formula
- The binary name `bb` clashes with babashka, which is why bb is not proposed for Homebrew's core formulae

## Decision

- Do not publish a tap yet
- Release binaries come from goreleaser on `v*` tags and `go install` also works

## Considered

- A tap at `adegoodyer/tap/bb`: needs the three pieces above, so it was put off

## Consequences

- Users install from the release binaries or with `go install github.com/adegoodyer/bb@latest`
- The tap can be added later with the three pieces listed in the context
