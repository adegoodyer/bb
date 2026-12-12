# Security policy

## Supported versions

- Only the latest release gets security fixes
- Upgrade with `go install github.com/adegoodyer/bb@latest` or the [latest release](https://github.com/adegoodyer/bb/releases/latest)

## Reporting a vulnerability

- Report privately through [GitHub security advisories](https://github.com/adegoodyer/bb/security/advisories/new)
- Don't open a public issue for a vulnerability
- Include the bb version (`bb --version`), your OS and steps to reproduce
- Expect a reply within 7 days

## In scope

- Exposure of API tokens: storage in the keyring or `hosts.yml`, the git credential helper, logs and error output
- Requests sent to hosts other than `api.bitbucket.org` and `bitbucket.org`
- Command injection through repository, branch or file names

## Out of scope

- Vulnerabilities in Bitbucket Cloud itself - report those to [Atlassian](https://www.atlassian.com/trust/security/report-a-vulnerability)
- Tokens stored in plain text when no system keyring is available - this is documented, and bb warns when it happens
