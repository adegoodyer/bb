# bb

Command-line tool for Bitbucket Cloud that works like GitHub's `gh`.

- Same commands, flags and output as `gh` where Bitbucket has an equivalent, so `gh` habits and scripts carry over
- Repositories: list, view, clone, set the default for a directory
- Pull requests: list, view, create, check out, diff
- `bb api` for any Bitbucket REST endpoint
- `--json`, `--jq` and `--template` output for scripting
- Merging, reviewing and commenting next; see [what's planned](docs/design.md#scope)
- Bitbucket Cloud (bitbucket.org) only - not Bitbucket Data Center/Server

## Install

1. Install bb:

   ```sh
   go install github.com/adegoodyer/bb@latest
   ```

   - Needs Go 1.27+; installs to `~/go/bin` (or `$GOBIN`), which must be on your `PATH`
   - Or download a binary from [releases](https://github.com/adegoodyer/bb/releases) and put it on your `PATH`

2. Check it runs:

   ```sh
   bb --version
   ```

   - Clashes with [babashka](https://babashka.org)'s `bb` - if both are installed, whichever is first on `PATH` wins

## Set up

### 1. Create an API token

1. Open <https://id.atlassian.com/manage-profile/security/api-tokens>
2. **Create API token with scopes** - not plain "Create API token"; Bitbucket rejects tokens without scopes
3. Name (e.g. `bb-cli`) and expiry (e.g. 1 month) -> **Next**
4. App: **Bitbucket** -> **Next**
5. Select scopes:

| Scope                         | Needed for                       |
| ----------------------------- | -------------------------------- |
| `read:user:bitbucket`         | login (required)                 |
| `read:workspace:bitbucket`    | login (required)                 |
| `read:repository:bitbucket`   | `repo` commands, clone, pull     |
| `write:repository:bitbucket`  | push                             |
| `read:pullrequest:bitbucket`  | `pr list/view/diff/checks`       |
| `write:pullrequest:bitbucket` | `pr create/merge/review/comment` |

6. **Next** -> **Create** -> copy the token (shown once)

### 2. Auth and Config

```sh
bb auth login
bb auth status
bb api user
```

- Choose HTTPS or SSH for git, then enter your Atlassian account email and paste the token
  - The email must be the one you log in to Atlassian with
- With more than one workspace, pick a default - used when a command doesn't name one
- Token expired -> create a new one and run `bb auth login` again

### 3. Git over HTTPS (if you chose HTTPS)

```sh
bb auth setup-git
```

- Makes git use your bb token for `https://bitbucket.org`, so clone, pull and push don't prompt
- Adds a `credential "https://bitbucket.org"` entry to your global git config
- Not needed for SSH - git uses your SSH key

### 4. Shell completion (optional)

```sh
echo 'eval "$(bb completion bash)"' >> ~/.bashrc
```

- Also `zsh`, `fish` and `powershell` - see `bb completion --help`

## Use

```sh
bb repo list
bb repo view example/app
bb repo view example/app --web

bb repo clone example/app
cd app && bb repo view

bb pr list
bb pr list --author @me
bb pr list --state merged -L 5
bb pr create --fill
bb pr checkout 123
bb pr view <number>
bb pr view <number> --comments
bb pr diff <number>
bb pr diff <number> --name-only

bb api 'repositories/{workspace}/{repo}/refs/branches' --paginate --jq '.[].name'
```

- Inside a clone, commands act on that repository; elsewhere, name it as `WORKSPACE/REPO`
- `BB_TOKEN` (+ `BB_EMAIL`) authenticate a single command, e.g. in CI; `BB_TOKEN` alone is sent as an access token

## More information

- `bb --help`, `bb <command> --help`
- [Command reference](docs/commands/bb.md)
- [Design and roadmap](docs/design.md)
- [Developing bb](DEVELOPMENT.md)
