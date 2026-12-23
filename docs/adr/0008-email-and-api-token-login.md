# 0008 - Log in with an email and an Atlassian API token, OAuth later

- Status: accepted (2026-12-12)
- Recorded: 2026-12-23, from docs/design.md (Auth) and the git history

## Context

- bb needs to authenticate to Bitbucket Cloud on a person's behalf
- An OAuth browser flow (the user approves bb in a browser and Bitbucket returns a token) needs an embedded OAuth consumer, which is an application registered with Bitbucket and a localhost callback to receive the result
- Bitbucket has no device flow, which is the OAuth variant gh uses where the user types a code shown by the CLI
- Atlassian API tokens, which a person creates in their account settings, work with basic authentication (HTTP basic auth, here the email and the token)

## Decision

- `bb auth login` asks for an email and an Atlassian API token, either prompted or with `--email` and `--with-token` reading the token from standard input
- The API is called with basic authentication using `email:token`
- Access tokens (repository, project or workspace) are accepted only through `BB_TOKEN`, which on its own is sent as a bearer token
- The OAuth browser flow is left for later

## Considered

- OAuth browser flow: needs the embedded consumer and the localhost callback described above and has no device flow to fall back on, so it was put off

## Consequences

- Login needs no registered application and works in a terminal without a browser
- The user creates the API token themselves before logging in
- Nothing is stored for OAuth, so there is no refresh logic to maintain
- Accounts are identified by email, which [0006](0006-several-accounts.md) builds on
