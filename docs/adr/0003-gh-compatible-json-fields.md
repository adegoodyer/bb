# 0003 - gh-compatible `--json` fields

- Status: accepted (2026-12-12)

## Context

- Bitbucket's response shapes differ from gh's (`id` vs `number`, `source.branch.name` vs `headRefName`)
- Bitbucket no longer exposes usernames, only nickname, display name and account ID
- Scripts written for `gh ... --json | jq` should keep working

## Decision

- `--json` uses gh's field names and value conventions
- `state`: `OPEN`, `MERGED`, `CLOSED` (DECLINED and SUPERSEDED both -> `CLOSED`)
- `author.login` = nickname; `author.accountId` and `author.name` added
- Bitbucket-only fields added in camelCase (`tasks`, `participants`, `closeSourceBranch`)
- `bb api` returns Bitbucket's raw responses

## Consequences

- Every command has a mapping layer from Bitbucket to gh's shape, which needs tests
- Some detail is lost (e.g. DECLINED vs SUPERSEDED); use `bb api` when it matters
