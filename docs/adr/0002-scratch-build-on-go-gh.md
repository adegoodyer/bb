# 0002 - Build from scratch on go-gh, not a fork of cli/cli

- Status: accepted (2026-12-12)

## Context

- Goal: output that matches gh closely
- cli/cli is tied closely to GitHub's GraphQL API and very large
- go-gh (MIT) provides the output packages gh itself uses: `tableprinter`, `jq`, `template`, `term`, `browser`, `text`

## Decision

- New cobra app using go-gh packages for output
- Copy small pieces of cli/cli (iostreams, json flag helpers, httpmock) where useful, keeping the MIT notice
- Code layout follows cli/cli (`pkg/cmd/<group>/<sub>`, `Options` struct + run func)

## Consequences

- Output formatting matches gh because it's the same code
- A gh command can be ported by reading its cli/cli package side by side
- Must track go-gh API changes
