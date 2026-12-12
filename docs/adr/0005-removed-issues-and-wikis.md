# 0005 - Explain Bitbucket's removed issues and wikis

- Status: accepted (2026-12-12)

## Context

- Atlassian removed Bitbucket Cloud's issue tracker and wikis on 2026-08-20
- Issue endpoints now return `410 Gone`; the OpenAPI spec no longer lists them
- v1 shipped `browse --wiki`, issue/wiki flags on `repo create`/`repo edit`, and planned `bb issue` for v2

## Decision

- Remove the issue and wiki flags from `repo create` and `repo edit`
- Keep `browse --wiki` (hidden) and add a hidden `bb issue`, both failing with an explanation that points to Jira
- `search issues` explains the same way; `issue` is marked "never" in the design doc's scope table
- Released as v0.1.3

## Consequences

- gh habits (`bb issue list`, `bb browse -w`) get a clear message instead of a 404/410
- The hidden commands stay out of help and completion
