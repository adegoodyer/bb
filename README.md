# bb

Command-line tool for Bitbucket Cloud that works like GitHub's `gh`.

- Same commands, flags and output as `gh` where Bitbucket has an equivalent, so `gh` habits and scripts carry over
- Repositories: list, view, clone, set the default for a directory
- Pull requests: list, view, create, check out, diff, review, comment, merge, close, checks, status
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
```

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

## More information

- `bb --help`, `bb <command> --help`
- [Command reference](docs/commands/bb.md)
- [Design and roadmap](docs/design.md)
- [Developing bb](DEVELOPMENT.md)
