# 0010 - Test against stubbed HTTP in CI and keep live tests opt-in

- Status: accepted (2026-12-12)
- Recorded: 2026-12-23, from docs/design.md (Testing and release), DEVELOPMENT.md and the git history

## Context

- Commands are built test-first and CI runs on every push and pull request
- The real Bitbucket API needs an account, tokens and sometimes a paid plan and its list endpoints lag a few seconds behind writes
- Reason for the split between stubbed and live tests beyond this is not recorded

## Decision

- Unit tests use an HTTP stub registry, modelled on cli/cli's `httpmock` and fake input and output streams and every command is tested in both terminal and piped modes
- CI never calls the live API
- Smoke tests that do call it sit behind the `//go:build live` tag and run against a test workspace, so they only run when a person asks for them

## Considered

- Not recorded

## Consequences

- CI is fast and needs no credentials
- A stub can drift from the real API, so stub fixtures must use the real response shapes and the live tests catch what the stubs miss (the first live run, in ee6ebe2, found several fixes)
- Live tests need saved credentials and a test account and some features can only be checked on a paid plan
