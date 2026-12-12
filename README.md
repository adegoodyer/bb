# bb

Command-line tool for Bitbucket Cloud that works like GitHub's `gh`.

- Same commands, flags and output as `gh` where Bitbucket has an equivalent, so `gh` habits and scripts carry over
- Repositories: list, view, clone, set the default for a directory
- Pull requests: list, view, create, check out, diff, review, comment, merge, close, checks, status
- Pipelines: list, view, watch, rerun and cancel runs; list, view and run pipelines; secrets, variables and caches
- Snippets (as `bb gist`): list, view, create, edit, rename, delete, clone
- Account: SSH and GPG keys, workspaces
- Search: code, repositories and pull requests
- `bb api` for any Bitbucket REST endpoint
- `--json`, `--jq` and `--template` output for scripting
- See [what's planned](docs/design.md#scope)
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

   | Scope                         | Needed for                                              |
   | ----------------------------- | ------------------------------------------------------- |
   | `read:user:bitbucket`         | login (required)                                        |
   | `read:workspace:bitbucket`    | login (required)                                        |
   | `read:repository:bitbucket`   | `repo list/view/clone/sync`, `browse`, git pull         |
   | `write:repository:bitbucket`  | git push, `repo fork`, deleting branches                |
   | `admin:repository:bitbucket`  | `repo create`, `repo edit`                              |
   | `delete:repository:bitbucket` | `repo delete`                                           |
   | `read:project:bitbucket`      | project picker in `repo create`                         |
   | `read:pullrequest:bitbucket`  | `pr list/view/diff/checks/status`, `status`             |
   | `write:pullrequest:bitbucket` | `pr create/merge/close/review/comment/edit/ready`       |
   | `read:pipeline:bitbucket`     | `run`/`workflow` list and view, `secret`/`variable`/`cache` list |
   | `write:pipeline:bitbucket`    | `run rerun/cancel`, `workflow run`, `cache delete`      |
   | `admin:pipeline:bitbucket`    | `secret set/delete`, `variable set/delete`              |
   | `read:snippet:bitbucket`      | `gist list/view/clone`                                  |
   | `write:snippet:bitbucket`     | `gist create/edit/rename`                               |
   | `delete:snippet:bitbucket`    | `gist delete`                                           |
   | `read:ssh-key:bitbucket`      | `ssh-key list`                                          |
   | `write:ssh-key:bitbucket`     | `ssh-key add`                                           |
   | `delete:ssh-key:bitbucket`    | `ssh-key delete`                                        |
   | `read:gpg-key:bitbucket`      | `gpg-key list`                                          |
   | `write:gpg-key:bitbucket`     | `gpg-key add`                                           |
   | `delete:gpg-key:bitbucket`    | `gpg-key delete`                                        |

   - Only add the scopes for what you'll use; a missing scope gives an error naming it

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
echo 'eval "$(bb completion -s bash)"' >> ~/.bashrc
```

- Also `zsh`, `fish` and `powershell` - see `bb completion --help`
- Completes commands, flags, flag values, branch names, repositories and open PR numbers

## Use

```sh
bb repo list
bb repo clone example/app
cd app
bb pr list
bb pr create --fill
bb run list
bb api 'repositories/{workspace}/{repo}/refs/branches' --paginate --jq '.[].name'
```

- Inside a clone, commands act on that repository; elsewhere, use `-R WORKSPACE/REPO`
- [More examples by area](docs/usage.md): pull requests, pipelines, secrets, snippets, search, scripting

## More information

- [Usage examples](docs/usage.md)
- `bb --help`, `bb <command> --help`
- `bb help environment`, `bb help formatting`, `bb help exit-codes`
- [Command reference](docs/commands/bb.md)
- [Design and roadmap](docs/design.md)
- [Developing bb](DEVELOPMENT.md)
