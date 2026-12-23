# 0007 - A hand-written API client, not generated from the OpenAPI spec

- Status: accepted (2026-12-12)
- Recorded: 2026-12-23, from docs/design.md (code layout) and the git history

## Context

- bb talks to the Bitbucket Cloud REST API (version 2.0), which Atlassian describes in a published OpenAPI specification (a machine-readable description of every endpoint)
- bb uses only a small part of that API
- Reason not recorded beyond the wish to include only the endpoints bb calls

## Decision

- Write the client by hand in `internal/bitbucket/`, with pagination and error decoding
- Include only the endpoints bb calls, with no code generated from the OpenAPI specification

## Considered

- Generating a client from the OpenAPI specification: not recorded beyond the decision above

## Consequences

- The client stays small and each endpoint's request and response shapes are written where they are used
- Each new command that needs an endpoint adds it by hand
- Facts the published specification doesn't state, such as the extra token scope that adding a deploy key needs, are found by trying the endpoint and recorded in the design document
