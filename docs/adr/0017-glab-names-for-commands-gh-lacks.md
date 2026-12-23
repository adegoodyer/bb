# 0017 - Name commands gh lacks as glab does

- Status: accepted (2026-12-13)
- Recorded: 2026-12-23, from docs/design.md (Command mappings) and the git history (103bc10, 233578d)

## Context

- bb follows gh's names ([0004](0004-gh-names-with-bitbucket-aliases.md)), but Bitbucket has features gh has no command for
- glab is GitLab's command line tool and GitLab has similar features

## Decision

- Pipeline schedules are `bb schedule`, as in glab, because GitHub keeps schedules in the workflow file so gh has no command
- Comments on a file or line are `bb pr comment --file`, `--line` and `--old-line`, as in glab, because gh can't comment on lines
- Pull request tasks are `bb pr task`, which has no equivalent in gh

## Considered

- Not recorded beyond choosing glab's names where glab has them

## Consequences

- People who use both gh and glab find the same names for these features
- The README and [comparison page](../comparison.md) list these commands as differences from gh
