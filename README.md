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

- Inside a clone, commands act on that repository; elsewhere, name it with `-R WORKSPACE/REPO` (or as the argument for `repo` commands)

### Repositories

```sh
bb repo list                             # default workspace, most recently updated first
bb repo list other-workspace -L 50
bb repo list --visibility private --language go
bb repo view example/app                 # description and README
bb repo view example/app --web           # open in the browser
bb repo clone example/app                # uses your git protocol (HTTPS or SSH)
bb repo clone example/app -- --depth 1   # extra git clone flags after --
bb repo set-default                      # pick the repo for a clone with several remotes
bb repo sync                             # fast-forward your local main branch

# Create and manage
bb repo create example/new --private --project WID
bb repo create new --private --source . --push    # publish an existing local repo
bb repo fork example/app --clone
bb repo edit example/app --description "Ticketing app" --default-branch develop
bb repo delete example/old
```

### Browse

```sh
bb browse                                # repository home page
bb browse 123                            # pull request 123
bb browse src/main.go:42                 # a file, at line 42
bb browse --actions                      # Pipelines
bb browse 123 --no-browser               # print the URL instead
```

### Pipelines

```sh
bb run list                              # recent runs
bb run list --branch main --status failure
bb run view 42                           # summary and steps (or pick one interactively)
bb run view 42 --log-failed              # logs of the failed steps
bb run watch 42 --exit-status            # follow until it finishes
bb run rerun 42
bb run cancel 42
bb workflow list                         # pipelines in bitbucket-pipelines.yml
bb workflow view deploy                  # steps and recent runs
bb workflow run deploy --ref main -f ENV=staging
```

- Runs are given by build number (`42` or `#42`), URL or `{uuid}`
- `bb pipeline` is an alias of `bb run`

### Secrets, variables and caches

```sh
bb secret set API_KEY                    # prompts; or --body, stdin, or --env-file .env
bb secret list
bb secret set NPM_TOKEN --workspace example --body "$NPM_TOKEN"
bb variable set REGION --body eu-west-1 --env Production
bb variable get REGION
bb cache list
bb cache delete go-mod                   # every version of that cache
```

- Secrets are secured pipeline variables: they can be set but never read back
- Repository level by default; `--workspace` for workspace variables, `--env` for a deployment environment

### Snippets

```sh
bb gist create deploy.sh -d "Deploy script"        # private unless --public
kubectl get pods | bb gist create --filename pods.txt
bb gist list
bb gist view kypj
bb gist edit kypj --add extra.sh
bb gist clone kypj
```

- `bb snippet` is an alias of `bb gist`; snippets are given by ID, `WORKSPACE/ID` or URL

### Search

```sh
bb search code "NewClient"                         # default workspace, default branches
bb search code retry -R example/app --language go
bb search repos api --visibility private
bb search prs "flaky test"                         # your PRs across the workspace
bb search prs timeout -R example/app --state open  # every PR in one repo
```

- Code search is lexical (words, not regex); repos and PRs match name/title and description

### Keys and workspaces

```sh
bb ssh-key add ~/.ssh/id_ed25519.pub --title "Work laptop"
bb ssh-key list
gpg --armor --export me@example.com | bb gpg-key add
bb org list                              # your workspaces (alias: bb workspace list)
```

### Across repositories

```sh
bb status                                # your open PRs and review requests in your workspace
bb status --workspace other --exclude other/legacy
```

- Review requests are checked in your 20 most recently updated repositories (`-L` to change)

### Pull requests

```sh
# Find
bb pr list                               # open PRs
bb pr list --author @me
bb pr list --state merged -L 5
bb pr list --base main --search "login"
bb pr list -R example/app --web

# Read
bb pr view 123
bb pr view                               # PR for the current branch
bb pr view 123 --comments
bb pr diff 123
bb pr diff 123 --name-only
bb pr diff 123 --exclude '*.lock'

# Work on
bb pr checkout 123
bb pr checkout 123 --branch review-123

# Review
bb pr status                             # current branch, yours, and ones waiting for your review
bb pr checks 123
bb pr checks 123 --watch
bb pr review 123 --approve
bb pr review 123 --request-changes --body "Please add tests"
bb pr comment 123 --body "Looks good"

# Finish
bb pr ready 123                          # out of draft
bb pr merge 123 --squash --delete-branch
bb pr close 123 --comment "Superseded by #124"
bb pr edit 123 --add-reviewer "Mona Lisa" --base develop

# Create
bb pr create --fill                      # title and description from your commits
bb pr create --title "Fix login" --body "Details" --reviewer "Mona Lisa"
bb pr create --fill --draft --base develop
bb pr create --fill --dry-run            # show what would be created
bb pr create --web
```

- PRs can be given as a number, a URL or a branch name
- People (`--author`, `--reviewer`) can be `@me`, a nickname, a display name or a `{uuid}`; quote names with spaces
- `bb pr create` adds the repository's default reviewers unless `--no-default-reviewers`

### Scripting

```sh
bb pr list --json number,title,author --jq '.[] | "\(.number) \(.author.login) \(.title)"'
bb repo view example/app --json defaultBranchRef --jq .defaultBranchRef.name
bb pr view 123 --json reviewDecision,additions,deletions
bb pr list --json number,title --template '{{range .}}#{{.number}} {{.title}}{{"\n"}}{{end}}'
```

- `--json` with no fields lists the available fields
- Output piped to another command is tab-separated with no colour, as with `gh`

### API

```sh
bb api user
bb api 'repositories/{workspace}/{repo}/refs/branches' --paginate --jq '.[].name'
bb api -X GET 'repositories/{workspace}/{repo}/pullrequests' -f state=MERGED --jq '.values[].title'
```

- `{workspace}`, `{repo}` and `{branch}` are filled in from the current clone
- `--paginate` follows every page and joins the results into one array
- `BB_TOKEN` (+ `BB_EMAIL`) authenticate a single command, e.g. in CI; `BB_TOKEN` alone is sent as an access token

### Configuration

```sh
bb config list
bb config set git_protocol ssh
bb config set pager "less -R"
```

## More information

- `bb --help`, `bb <command> --help`
- `bb help environment`, `bb help formatting`, `bb help exit-codes`
- [Command reference](docs/commands/bb.md)
- [Design and roadmap](docs/design.md)
- [Developing bb](DEVELOPMENT.md)
