# 0018 - Check in bb what Bitbucket accepts without validating

- Status: accepted (2026-12-13)
- Recorded: 2026-12-23, from docs/design.md (Command mappings), DEVELOPMENT.md and the git history (103bc10, 233578d)

## Context

- Bitbucket accepts some input it should reject: inline comments on files and lines that aren't in the diff and schedules for pipelines or branches that don't exist
- Reason for checking in bb beyond this is not recorded

## Decision

- `pr comment --file` and `--line` check against the diff (`DiffLines`) that the file and lines are in it
- `schedule create` checks that the pipeline exists
- `run list --created` filters by date in bb, because the API only matches an exact time and an invalid date is an error where gh lists nothing

## Considered

- Not recorded

## Consequences

- Users get an error at the command instead of a comment or schedule that never works
- bb needs an extra request or a diff to check and must keep its checks in step with what Bitbucket really does
