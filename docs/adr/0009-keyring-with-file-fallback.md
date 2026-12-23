# 0009 - Keep tokens in the operating system keyring, with a file as the fallback

- Status: accepted (2026-12-12)
- Recorded: 2026-12-23, from docs/design.md (Auth) and the git history

## Context

- bb stores an API token for each account between runs
- Reason not recorded beyond the behaviour described below

## Decision

- Store the token in the operating system's keyring through `zalando/go-keyring`
- When no keyring is available, write the token in plain text to `hosts.yml` with permissions 0600 (readable only by the owner) and print a warning

## Considered

- Not recorded

## Consequences

- On machines with a keyring the token is not in any file
- On machines without one the token sits in `hosts.yml` so login still works and the warning tells the user
- `hosts.yml` therefore holds a token only when the keyring could not be used
