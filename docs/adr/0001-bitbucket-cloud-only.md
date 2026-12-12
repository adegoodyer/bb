# 0001 - Bitbucket Cloud only

- Status: accepted (2026-12-12)

## Context

- Bitbucket Cloud (REST 2.0) and Data Center (REST 1.0) have different APIs, naming (`workspace` vs `PROJECT`), auth and features (Pipelines and issues exist only in Cloud)

## Decision

- Target Cloud only
- API calls go through an interface; nothing Data Center-specific is built

## Consequences

- One backend to build and test
- Adding Data Center later = a second implementation of the interface plus per-command feature checks
- No `--hostname`; `hosts.yml` has one entry, `bitbucket.org`
