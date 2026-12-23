# 0015 - Format flag help in bb, not with pflag

- Status: accepted (2026-12-12)
- Recorded: 2026-12-23, from DEVELOPMENT.md and the git history (b01556c)

## Context

- bb keeps gh's layout for flag help and uses cobra, which prints flags through the pflag library
- pflag's own `FlagUsages` changes its layout between releases and with pflag 1.1.0 the layout differed from gh's

## Decision

- Flag help comes from `cmdutil.FlagUsages`, which formats it in bb
- `task docs` reformats the flag blocks that cobra/doc generates in the same way, so the generated command reference matches the help

## Considered

- Using pflag's `FlagUsages` as it stands: its layout changed between releases

## Consequences

- Help output stays the same across pflag upgrades
- bb carries its own formatter to maintain and generated docs need the extra `task docs` step
