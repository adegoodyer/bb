# Using bb

Examples by area; `bb <command> --help` has every flag.

- Inside a clone, commands act on that repository; elsewhere, name it with `-R WORKSPACE/REPO` (or as the argument for `repo` commands)

## Accounts

```sh
bb auth login                            # log in, or add another account
bb auth status                           # every account, the active one first
bb auth switch                           # the other account, or pick from a list
bb auth switch --user me@example.com     # by email, or nickname if only one account has it
bb auth logout --user me@example.com     # forget it here; doesn't revoke the token

# One command as another account, without switching
BB_EMAIL=me@example.com BB_TOKEN=$(bb auth token --user me@example.com) bb pr list
```

- Setting up a second account: [README](../README.md#5-add-more-accounts-optional)
- bb and git over HTTPS use the account that belongs to the repository's workspace, whichever is active
- The active account is used when both or neither belong to it, and for your own keys and `bb api user`
- After joining a workspace, run `bb auth status` so bb knows which account belongs to it
- Each account has its own default workspace, which changes when you switch; set it with `bb config set default_workspace NAME`
- Switching applies to every terminal
- If the account for a workspace has no working token, the command fails rather than trying another account

## Repositories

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
bb repo rename widgets                   # updates your remote too
bb repo delete example/old

# Deploy keys (read-only)
bb repo deploy-key list
bb repo deploy-key add ~/.ssh/app_deploy.pub --title "CI"
bb repo deploy-key delete 7
bb ruleset list                          # branch restrictions, by pattern or branch type
bb ruleset check                         # what applies to the current branch, or to one you name
```

## Pull requests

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
bb pr comment 123 --file main.go --line 42 --body "Needs a test"   # or a range: --line 10:15
bb pr comment 123 --file main.go --old-line 7 --body "Why remove this?"
bb pr task list 123                      # things to do before merging
bb pr task create 123 --body "Add a test"
bb pr task resolve 123 78161391          # the task ID; reopen and delete work the same way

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

## Pipelines

```sh
bb run list                              # recent runs
bb run list --branch main --status failure
bb run list --created ">=2026-12-01"      # also a day, or a range: 2026-12-01..2026-12-13
bb run view 42                           # summary and steps (or pick one interactively)
bb run view 42 --log-failed              # logs of the failed steps
bb run watch 42 --exit-status            # follow until it finishes
bb run rerun 42
bb run cancel 42
bb workflow list                         # pipelines in bitbucket-pipelines.yml
bb workflow view deploy                  # steps and recent runs
bb workflow run deploy --ref main -f ENV=staging
bb schedule create nightly --cron "0 3 * * *"  # in UTC, on the main branch unless --ref is given
bb schedule list
bb schedule disable 1a2b3c4d             # the ID, or the start of it; enable turns it back on
bb schedule delete 1a2b3c4d
bb run list --event schedule             # the runs that schedules started
```

- Runs are given by build number (`42` or `#42`), URL or `{uuid}`
- `bb pipeline` is an alias of `bb run`

## Secrets, variables and caches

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

## Downloads

```sh
bb downloads upload dist/app_linux.tar.gz dist/app_darwin.tar.gz
bb downloads upload dist/app_linux.tar.gz --clobber   # replace a file of the same name
bb downloads list
bb downloads get app_linux.tar.gz                    # into the current directory
bb downloads get -p "*.tar.gz" -D dist               # by glob pattern, into dist/
bb downloads get notes.txt -O -                      # to standard output
bb downloads delete app_old.zip
```

- A flat list of files per repository: no tags, notes or drafts, so gh's `release` commands don't apply

## Snippets

```sh
bb gist create deploy.sh -d "Deploy script"        # private unless --public
kubectl get pods | bb gist create --filename pods.txt
bb gist list
bb gist view kypj
bb gist edit kypj --add extra.sh
bb gist clone kypj
```

- `bb snippet` is an alias of `bb gist`; snippets are given by ID, `WORKSPACE/ID` or URL

## Search

```sh
bb search code "NewClient"                         # default workspace, default branches
bb search code retry -R example/app --language go
bb search repos api --visibility private
bb search prs "flaky test"                         # your PRs across the workspace
bb search prs timeout -R example/app --state open  # every PR in one repo
```

- Code search is lexical (words, not regex); repos and PRs match name/title and description

## Browse

```sh
bb browse                                # repository home page
bb browse 123                            # pull request 123
bb browse src/main.go:42                 # a file, at line 42
bb browse --actions                      # Pipelines
bb browse 123 --no-browser               # print the URL instead
```

## Keys and workspaces

```sh
bb ssh-key add ~/.ssh/id_ed25519.pub --title "Work laptop"
bb ssh-key list
gpg --armor --export me@example.com | bb gpg-key add
bb org list                              # your workspaces (alias: bb workspace list)
```

## Across repositories

```sh
bb status                                # your open PRs and review requests in your workspace
bb status --workspace other --exclude other/legacy
```

- Review requests are checked in your 20 most recently updated repositories (`-L` to change)

## Scripting

```sh
bb pr list --json number,title,author --jq '.[] | "\(.number) \(.author.login) \(.title)"'
bb repo view example/app --json defaultBranchRef --jq .defaultBranchRef.name
bb pr view 123 --json reviewDecision,additions,deletions
bb pr list --json number,title --template '{{range .}}#{{.number}} {{.title}}{{"\n"}}{{end}}'
```

- `--json` with no fields lists the available fields
- Output piped to another command is tab-separated with no colour, as with `gh`

## API

```sh
bb api user
bb api 'repositories/{workspace}/{repo}/refs/branches' --paginate --jq '.[].name'
bb api -X GET 'repositories/{workspace}/{repo}/pullrequests' -f state=MERGED --jq '.values[].title'
```

- `{workspace}`, `{repo}` and `{branch}` are filled in from the current clone
- `--paginate` follows every page and joins the results into one array
- `BB_TOKEN` (+ `BB_EMAIL`) authenticate a single command, e.g. in CI; `BB_TOKEN` alone is sent as an access token

## Configuration

```sh
bb config list
bb config set git_protocol ssh
bb config set pager "less -R"
```
