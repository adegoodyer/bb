# 0013 - Never move or recreate a pushed tag

- Status: accepted (2026-12-12)
- Recorded: 2026-12-23, from DEVELOPMENT.md (CI and releases) and the git history

## Context

- A release is made by pushing a `v*` tag, which goreleaser turns into a GitHub release
- Go's module proxy and checksum database keep the first version of a tag they see
- Reason for the rule beyond that is not recorded

## Decision

- Commit and merge first, then tag the merged commit
- Never move or recreate a pushed tag
- To correct a bad release, publish a new patch version

## Considered

- Moving a tag to a fixed commit: not recorded as weighed, but the proxy would keep serving the first version

## Consequences

- Anyone installing with `go install` gets the same code for a given version
- A mistake costs a new patch version instead of a fix in place
