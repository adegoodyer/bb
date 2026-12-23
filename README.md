# bb

**Bitbucket Cloud on the command line, the way `gh` does GitHub and `glab` does GitLab.**

[![CI](https://github.com/adegoodyer/bb/actions/workflows/ci.yml/badge.svg)](https://github.com/adegoodyer/bb/actions/workflows/ci.yml)
[![govulncheck](https://github.com/adegoodyer/bb/actions/workflows/govulncheck.yml/badge.svg)](https://github.com/adegoodyer/bb/actions/workflows/govulncheck.yml)
[![Release](https://img.shields.io/github/v/release/adegoodyer/bb)](https://github.com/adegoodyer/bb/releases/latest)
[![Downloads](https://img.shields.io/github/downloads/adegoodyer/bb/total)](https://github.com/adegoodyer/bb/releases)
[![Go version](https://img.shields.io/github/go-mod/go-version/adegoodyer/bb)](go.mod)
[![Go Reference](https://pkg.go.dev/badge/github.com/adegoodyer/bb.svg)](https://pkg.go.dev/github.com/adegoodyer/bb)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

`bb` brings pull requests, pipelines, repositories and more to your terminal. It copies GitHub CLI's commands, flags, output and `--json` field names wherever Bitbucket has an equivalent, so `gh` habits and scripts carry over.

![bb showing pull request status, a pull request, its checks, pipeline runs and JSON output](docs/demo/demo.gif)

<sub>Recorded with made-up example data.</sub>

> [!NOTE]
> bb is pre-1.0, so details may still change between minor releases. It supports Bitbucket Cloud (bitbucket.org) only, not Bitbucket Data Center or Server.

## Features

- **Pull requests:** list, view, create, check out, diff, review, comment (on lines too), tasks, edit, merge, close, checks and status, including drafts and default reviewers
- **Pipelines:** list, view, watch, rerun and cancel runs; run custom pipelines with variables; read step logs; schedule pipelines with cron
- **Secrets, variables and caches:** at repository, workspace and deployment-environment level, including `.env` files
- **Repositories:** list, view, create, clone, fork, sync, edit, rename and delete; deploy keys; branch restrictions; a default repository per directory
- **Downloads:** upload, list, get and delete files in a repository's Downloads, such as release builds
- **Snippets** (as `bb gist`): create, view, edit, rename, clone and delete
- **Search:** code, repositories and pull requests across a workspace
- **Account:** several logins, chosen automatically by workspace; SSH keys, GPG keys and workspaces
- **Scripting:** `--json`, `--jq` and `--template` on list and view commands, with gh's field names
- **Any endpoint:** `bb api` calls the Bitbucket REST API, with pagination, placeholders and jq filtering
- **Git integration:** works out the repository from your git remotes, and acts as a git credential helper for HTTPS
- **Shell completion:** commands, flags, branches, repositories and open PR numbers, for bash, zsh, fish and PowerShell

## Installation

### Pre-built binaries

Download the archive for your platform from the [latest release](https://github.com/adegoodyer/bb/releases/latest), extract it and put `bb` on your `PATH`.

- Linux, macOS and Windows, on amd64 and arm64
- Each release includes `checksums.txt` for verifying the download

### With Go

```sh
go install github.com/adegoodyer/bb@latest
```

- Needs Go 1.27.5 or later; installs to `$GOBIN` (default `~/go/bin`)

### Check the install

```sh
bb --version
```

> [!TIP]
> [babashka](https://babashka.org) also installs a binary called `bb`. If you have both, whichever comes first on your `PATH` wins.

## Getting started

### 1. Create an API token

bb authenticates with an Atlassian API token that has Bitbucket scopes.

1. Open [Atlassian API tokens](https://id.atlassian.com/manage-profile/security/api-tokens)
2. Choose **Create API token with scopes**. Bitbucket rejects tokens made with plain "Create API token"
3. Enter a name (e.g. `bb-cli`) and an expiry, then choose **Next**
4. Choose the **Bitbucket** app, then **Next**
5. Select the scopes for the commands you'll use (see below), choose **Create**, and copy the token

<details>
<summary>Which scopes does each command need?</summary>

| Scope                         | Needed for                                                                  |
| ----------------------------- | --------------------------------------------------------------------------- |
| `read:user:bitbucket`         | login (required)                                                            |
| `read:workspace:bitbucket`    | login (required)                                                            |
| `read:repository:bitbucket`   | `repo list/view/clone/sync`, `browse`, `downloads list/get`, git pull       |
| `write:repository:bitbucket`  | git push, `repo fork`, `downloads upload/delete`, deleting branches         |
| `admin:repository:bitbucket`  | `repo create/edit/rename`, `repo deploy-key`, `ruleset`                     |
| `delete:repository:bitbucket` | `repo delete`                                                               |
| `read:project:bitbucket`      | project picker in `repo create`                                             |
| `read:pullrequest:bitbucket`  | `pr list/view/diff/checks/status`, `status`                                 |
| `write:pullrequest:bitbucket` | `pr create/merge/close/review/comment/edit/ready`, `pr task` changes        |
| `read:pipeline:bitbucket`     | `run`/`workflow` list and view, `secret`/`variable`/`cache`/`schedule` list |
| `write:pipeline:bitbucket`    | `run rerun/cancel`, `workflow run`, `cache delete`, `schedule` changes      |
| `admin:pipeline:bitbucket`    | `secret set/delete`, `variable set/delete`                                  |
| `read:snippet:bitbucket`      | `gist list/view/clone`                                                      |
| `write:snippet:bitbucket`     | `gist create/edit/rename`                                                   |
| `delete:snippet:bitbucket`    | `gist delete`                                                               |
| `read:ssh-key:bitbucket`      | `ssh-key list`                                                              |
| `write:ssh-key:bitbucket`     | `ssh-key add`, `repo deploy-key add` (with `admin:repository`)              |
| `delete:ssh-key:bitbucket`    | `ssh-key delete`                                                            |
| `read:gpg-key:bitbucket`      | `gpg-key list`                                                              |
| `write:gpg-key:bitbucket`     | `gpg-key add`                                                               |
| `delete:gpg-key:bitbucket`    | `gpg-key delete`                                                            |

If a token is missing a scope, bb's error names it.

</details>

### 2. Log in

```sh
bb auth login
bb auth status
```

- Choose HTTPS or SSH for git, then enter your Atlassian account email and paste the token
- If you can access more than one workspace, pick a default for commands that don't name one
- The token is kept in your system keyring, or in `~/.config/bb/hosts.yml` (readable only by you) when no keyring is available
- To use more than one account, such as personal and work, see [step 5](#5-add-more-accounts-optional)
- In CI and scripts, set `BB_TOKEN` and `BB_EMAIL` instead; see `bb help environment`

### 3. Set up git over HTTPS (if you chose HTTPS)

```sh
bb auth setup-git
```

- Registers bb as git's credential helper for `https://bitbucket.org`, so clone, pull and push use your token
- Not needed with SSH

### 4. Enable shell completion (optional)

```sh
echo 'eval "$(bb completion -s bash)"' >> ~/.bashrc
```

- Use `zsh`, `fish` or `powershell` in place of `bash` as needed

### 5. Add more accounts (optional)

For example, a personal and a work account:

1. Sign in to Atlassian as the other account and create a token for it, as in step 1
2. Add it to bb, then check that both are listed with their workspaces:

   ```sh
   bb auth login                        # the other account's email and token
   bb auth status
   ```

3. With HTTPS, run `bb auth setup-git` again if you last ran it with v0.9.0 or earlier

bb picks the account for you:

| Belongs to the workspace         | Account used                  |
| -------------------------------- | ----------------------------- |
| One of your accounts             | That one, whichever is active |
| Several of them, or none         | The active one                |
| No workspace, as in `bb ssh-key` | The active one                |

- The account you logged in to last is the active one; change it with `bb auth switch`
- Accounts are told apart by email: logging in with the same email replaces that account's token
- After joining a workspace, run `bb auth status` so bb knows which account belongs to it
- Git over HTTPS follows the same rules; over SSH, your SSH keys decide
- See [more account commands](docs/usage.md#accounts)

## Usage

Inside a clone, bb acts on that repository. Elsewhere, pass `-R WORKSPACE/REPO`.

```sh
bb repo clone example/app && cd app

bb pr create --fill --draft              # open a draft PR for the current branch
bb pr status                             # your PRs and review requests
bb pr checkout 42                        # check out a PR locally
bb pr comment 42 --file main.go --line 7 --body "Needs a test"
bb pr merge 42 --squash --delete-branch

bb workflow run deploy -f ENV=staging    # run a custom pipeline
bb run watch                             # follow a pipeline run
bb schedule create nightly --cron "0 3 * * *"   # every night at 03:00 UTC

bb ruleset check                         # the rules on the current branch
bb secret set API_KEY < key.txt
bb pr list --json number,title --jq '.[] | "#\(.number) \(.title)"'
bb api 'repositories/{workspace}/{repo}/refs/branches' --paginate --jq '.[].name'
```

See [more examples by area](docs/usage.md).

## Commands

| Command                    | Description                                                    |
| -------------------------- | -------------------------------------------------------------- |
| `bb auth`                  | Log in and out, switch accounts, set up git credentials        |
| `bb pr`                    | Work with pull requests                                        |
| `bb repo`                  | Work with repositories                                         |
| `bb run`                   | View, watch, rerun and cancel pipeline runs (alias `pipeline`) |
| `bb workflow`              | List, view and run the pipelines in `bitbucket-pipelines.yml`  |
| `bb schedule`              | List, create, enable, disable and delete pipeline schedules    |
| `bb secret`                | Manage secured pipeline variables                              |
| `bb variable`              | Manage plain pipeline variables                                |
| `bb cache`                 | List and delete pipeline caches                                |
| `bb gist`                  | Work with snippets (alias `snippet`)                           |
| `bb search`                | Search code, repositories and pull requests                    |
| `bb browse`                | Open a repository, file, branch or PR in the browser           |
| `bb status`                | Your open PRs and review requests across a workspace           |
| `bb ssh-key`, `bb gpg-key` | Manage your SSH and GPG keys                                   |
| `bb downloads`             | Upload, list, get and delete files in a repository's Downloads |
| `bb ruleset`               | View branch restrictions, and which apply to a branch          |
| `bb org`                   | List workspaces (alias `workspace`)                            |
| `bb api`                   | Make an authenticated Bitbucket API request                    |
| `bb config`                | Get and set configuration                                      |
| `bb completion`            | Generate shell completion scripts                              |

Run `bb <command> --help` for subcommands and flags, or see the [command reference](docs/commands/bb.md).

### Differences from gh

- Bitbucket features take gh's names: pipelines are `run` and `workflow`, snippets are `gist`, workspaces are `org`
- gh commands with no Bitbucket equivalent are left out, such as releases, labels and Codespaces
- Some commands have no gh equivalent: `bb pr task`, `bb schedule`, and `bb pr comment` on a file or line
- Bitbucket Cloud removed issues and wikis in August 2026, so `bb issue` explains that instead of failing
- The full mapping and every deliberate difference are in the [design document](docs/design.md)
- Coming from GitLab? See [bb, gh and glab](docs/comparison.md) for the matching commands

## Documentation

- [Usage examples](docs/usage.md)
- [bb, gh and glab compared](docs/comparison.md)
- [Command reference](docs/commands/bb.md), also available as `bb help reference`
- Help topics: `bb help environment`, `bb help formatting`, `bb help exit-codes`
- [Design and roadmap](docs/design.md)
- [Architecture decision records](docs/adr/README.md)

## Contributing

Bug reports and pull requests are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines, and [DEVELOPMENT.md](DEVELOPMENT.md) for building and testing.

To report a security vulnerability, follow [SECURITY.md](SECURITY.md) rather than opening a public issue.

## License

[MIT](LICENSE)

bb is an independent project, not affiliated with or endorsed by Atlassian, GitHub or GitLab. Its design follows the [GitHub CLI](https://github.com/cli/cli), and it uses [go-gh](https://github.com/cli/go-gh) for terminal output, jq and templates.
