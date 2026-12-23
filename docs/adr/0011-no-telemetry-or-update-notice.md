# 0011 - No telemetry and no update-available notice

- Status: accepted (2026-12-12)
- Recorded: 2026-12-23, from docs/design.md (Matching gh) and the git history

## Context

- gh can tell the user when a newer version exists
- Reason not recorded

## Decision

- bb sends no telemetry (usage data sent to its author) and prints no notice that an update is available

## Considered

- Not recorded

## Consequences

- bb has no code that reports usage or checks for new versions
- Users find new releases on the GitHub releases page
- This is a deliberate difference from gh, listed in the design document
