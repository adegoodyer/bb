# 0014 - Send credentials only to Bitbucket's own hosts

- Status: accepted (2026-12-12)
- Recorded: 2026-12-23, from DEVELOPMENT.md and the git history (a58458e)

## Context

- Bitbucket redirects some downloads and content to other hosts, such as file storage
- Following a redirect or an absolute URL could send the user's token to a host that isn't Bitbucket
- A fix was made on 2026-12-12 after credentials were found to be sent to such hosts on redirects and on absolute API URLs

## Decision

- The HTTP client, through `AuthTransport`, adds credentials only to requests for `https://api.bitbucket.org` and `https://bitbucket.org`

## Considered

- Not recorded

## Consequences

- A download that redirects to another host is fetched from there without credentials
- Any new host bb needs to authenticate to must be added to the transport on purpose
