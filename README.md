# bb

CLI for Bitbucket Cloud, mirroring `gh` commands, flags and output where possible.

## Install

```sh
go install github.com/adegoodyer/bb@latest
```

- Or download a binary from [releases](https://github.com/adegoodyer/bb/releases)
- Clashes with [babashka](https://babashka.org)'s `bb` binary - whichever is first on `PATH` wins

## Authenticate

### Create an API token

1. Open <https://id.atlassian.com/manage-profile/security/api-tokens>
2. **Create API token with scopes** - not plain "Create API token"; Bitbucket rejects tokens without scopes
3. Name (e.g. `bb-cli`) and expiry (e.g. 1 month) -> **Next**
4. App: **Bitbucket** -> **Next**
5. Scopes:

| Scope                         | Needed for                       |
| ----------------------------- | -------------------------------- |
| `read:user:bitbucket`         | login (required)                 |
| `read:workspace:bitbucket`    | login (required)                 |
| `read:repository:bitbucket`   | `repo` commands, clone           |
| `write:repository:bitbucket`  | push, `repo` edits               |
| `read:pullrequest:bitbucket`  | `pr list/view/diff/checks`       |
| `write:pullrequest:bitbucket` | `pr create/merge/review/comment` |

6. **Next** -> **Create** -> copy the token (shown once)

- Expired token -> create a new one and run `bb auth login` again

### Log in

- `bb auth login` - prompts for your Atlassian account email and the token
  - Email must be the one you log in to Atlassian with
- `bb auth login --email me@example.com --with-token < token.txt` - non-interactive
- `BB_TOKEN` (+ `BB_EMAIL` for an API token) - per command; `BB_TOKEN` alone is sent as a Bearer access token

## Usage

```sh
bb auth status
bb api user
bb api user/workspaces --paginate --jq '.[].workspace.slug'
```

- [Command reference](docs/commands/bb.md)
- [Design](docs/design.md)

## Development

```sh
task test
task lint
task build
task docs
```
