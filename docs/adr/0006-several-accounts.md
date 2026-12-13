# 0006 - Several accounts, identified by email and chosen by workspace

- Status: accepted (2026-12-13)

## Context

- People have more than one Atlassian account, such as personal and work, each with its own API token
- gh stores several accounts per host, keyed by username, with one active (`gh auth switch`)
- With one active account, switching in one terminal changes every other, so a command or `git push` can run as the wrong person
- Bitbucket has no public usernames; nicknames aren't unique, and one person's accounts often share one

## Decision

- Copy gh's commands: `auth login` adds an account and makes it active; `auth switch`; `--user` on `logout` and `token`
- Accounts are keyed by email, in `hosts.yml` and in the keyring; `--user` also takes a nickname when only one account has it
- A command uses the account that belongs to the workspace it acts on, for all its requests; the active account is used when several or none do, or when there's no workspace
- Which workspaces an account belongs to is recorded by `auth login` and refreshed by `auth status`
- The default workspace belongs to the account, so it changes on a switch; `config.yml` holds it only when nobody is logged in
- One token per account: logging in again with the same email replaces it

## Consequences

- Files from v0.9.0 and earlier are read as they are and rewritten in the new layout on the next change; older versions can't read the new layout
- Messages show `nickname (email)`, where gh shows the username
- Differs from gh, which always uses the active account
- If the chosen account has no token, the command fails rather than trying another
- A workspace joined since the last login or `auth status` uses the active account until refreshed
- Git over HTTPS needs `credential.https://bitbucket.org.useHttpPath`, set by `auth setup-git`; earlier setups need it run again
- `BB_TOKEN` and `BB_EMAIL` still override everything
