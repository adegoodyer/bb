# 0004 - gh command names, Bitbucket names as aliases

- Status: accepted (2026-12-12)

## Context

- Some gh concepts have close Bitbucket equivalents under different names (Actions/Pipelines, gists/Snippets, orgs/workspaces)
- Some have none (releases, labels, Projects, Discussions)
- Bitbucket has concepts gh lacks (workspaces, projects, PR tasks, default reviewers)

## Decision

- Commands use gh's names; Bitbucket's names are cobra aliases (`bb pipeline` -> `bb run`, `bb snippet` -> `bb gist`)
- gh features with no equivalent are left out, not faked
- Bitbucket-only features become extra subcommands or flags (e.g. `--project`, `--strategy`, `--no-default-reviewers`)

## Consequences

- gh muscle memory and scripts carry over
- `bb --help` shows both names
