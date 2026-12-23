# 0016 - Repository Downloads get their own command, not gh's release

- Status: accepted (2026-12-12)
- Recorded: 2026-12-23, from docs/design.md (Command mappings) and the git history (36d56d2)

## Context

- Bitbucket's Downloads is a place for files attached to a repository
- gh's `release` has tags, notes and drafts, which Downloads has none of

## Decision

- Add `bb downloads` (alias `download`) with `list`, `upload`, `get` and `delete`
- `get` follows the flags of gh's `release download`: `-p`, `-D`, `-O`, `--clobber` and `--skip-existing`, with a picker in a terminal
- `upload` refuses to replace a file of the same name without `--clobber`, where Bitbucket replaces silently

## Considered

- Mapping Downloads to gh's `release`: rejected because Downloads has no tags, notes or drafts

## Consequences

- `release` stays in the list of gh groups with no Bitbucket equivalent
- `downloads` is Bitbucket-only, so it is listed among the differences from gh
