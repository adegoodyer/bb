# bb, gh and glab

How `bb` compares with GitHub's [`gh`](https://cli.github.com) and GitLab's [`glab`](https://docs.gitlab.com/cli/), for people who already know one of them.

- Checked on 2026-12-13 against gh 2.102.0 and glab 1.138.0; both change often, so check their own help for anything newer
- bb follows gh, so gh users can mostly swap the command name; glab users should start with the command map
- Reasons for bb's differences from gh are in the [design document](design.md#command-mappings)

## Command map

"-" means there's no dedicated command.

### Pull and merge requests

| Task                        | bb                              | gh                              | glab                                    |
| --------------------------- | ------------------------------- | ------------------------------- | --------------------------------------- |
| List                        | `bb pr list`                    | `gh pr list`                    | `glab mr list`                          |
| View                        | `bb pr view 42`                 | `gh pr view 42`                 | `glab mr view 42`                       |
| Create from commits         | `bb pr create --fill`           | `gh pr create --fill`           | `glab mr create --fill`                 |
| Check out                   | `bb pr checkout 42`             | `gh pr checkout 42`             | `glab mr checkout 42`                   |
| Diff                        | `bb pr diff 42`                 | `gh pr diff 42`                 | `glab mr diff 42`                       |
| Comment                     | `bb pr comment 42`              | `gh pr comment 42`              | `glab mr note 42`                       |
| Comment on a line           | `bb pr comment 42 --file F --line 7` | -                          | `glab mr note create 42 --file F --line 7` |
| Tasks on a pull request     | `bb pr task list 42`            | -                               | -                                       |
| Approve                     | `bb pr review 42 --approve`     | `gh pr review 42 --approve`     | `glab mr approve 42`                    |
| Withdraw approval           | `bb pr review 42 --undo`        | -                               | `glab mr revoke 42`                     |
| Edit                        | `bb pr edit 42`                 | `gh pr edit 42`                 | `glab mr update 42`                     |
| Mark ready                  | `bb pr ready 42`                | `gh pr ready 42`                | `glab mr update 42 --ready`             |
| CI status                   | `bb pr checks 42`               | `gh pr checks 42`               | `glab ci get --merge-request 42`        |
| Squash and delete branch    | `bb pr merge 42 --squash -d`    | `gh pr merge 42 --squash -d`    | `glab mr merge 42 --squash -d`          |
| Close                       | `bb pr close 42`                | `gh pr close 42`                | `glab mr close 42`                      |
| Waiting for your review     | `bb status`                     | `gh status`                     | `glab mr list --reviewer=@me`           |

### Pipelines

| Task                        | bb                              | gh                              | glab                                    |
| --------------------------- | ------------------------------- | ------------------------------- | --------------------------------------- |
| List runs                   | `bb run list`                   | `gh run list`                   | `glab ci list`                          |
| View a run                  | `bb run view 42`                | `gh run view 42`                | `glab ci get --pipeline-id 42`          |
| Follow a run                | `bb run watch 42`               | `gh run watch 42`               | `glab ci status --live`                 |
| Read logs                   | `bb run view 42 --log`          | `gh run view 42 --log`          | `glab ci trace`                         |
| Start a run                 | `bb workflow run deploy`        | `gh workflow run deploy`        | `glab ci run`                           |
| Run again                   | `bb run rerun 42`               | `gh run rerun 42`               | `glab ci retry` (one job)               |
| Cancel                      | `bb run cancel 42`              | `gh run cancel 42`              | `glab ci cancel pipeline 42`            |
| Schedule a pipeline         | `bb schedule create`            | `on: schedule` in the workflow  | `glab schedule create`                  |
| Set a secret                | `bb secret set NAME`            | `gh secret set NAME`            | `glab variable set NAME --hidden`       |
| Set a variable              | `bb variable set NAME`          | `gh variable set NAME`          | `glab variable set NAME`                |
| List caches                 | `bb cache list`                 | `gh cache list`                 | -                                       |

### Repositories and the rest

| Task                        | bb                              | gh                              | glab                                    |
| --------------------------- | ------------------------------- | ------------------------------- | --------------------------------------- |
| Clone                       | `bb repo clone team/app`        | `gh repo clone team/app`        | `glab repo clone team/app`              |
| Create                      | `bb repo create`                | `gh repo create`                | `glab repo create`                      |
| Fork                        | `bb repo fork`                  | `gh repo fork`                  | `glab repo fork`                        |
| Change settings             | `bb repo edit`                  | `gh repo edit`                  | `glab repo update`                      |
| Deploy keys                 | `bb repo deploy-key list`       | `gh repo deploy-key list`       | `glab deploy-key list`                  |
| Rules for a branch          | `bb ruleset check main`         | `gh ruleset check main`         | -                                       |
| Open in the browser         | `bb browse`                     | `gh browse`                     | `glab repo view --web`                  |
| Create a snippet            | `bb gist create`                | `gh gist create`                | `glab snippet create --title TITLE`     |
| Search code                 | `bb search code`                | `gh search code`                | `glab search semantic` (beta)           |
| Share build files           | `bb downloads upload`           | `gh release upload`             | `glab release upload`                   |
| Switch account              | `bb auth switch`                | `gh auth switch`                | -                                       |
| Call the API                | `bb api`                        | `gh api`                        | `glab api`                              |

- bb also accepts Bitbucket's names: `bb pipeline` for `run`, `bb snippet` for `gist`, `bb workspace` for `org`

## What bb doesn't have

Not offered by Bitbucket Cloud or its API:

- **Issues:** removed in August 2026, so `bb issue` points to Jira instead of `gh issue` / `glab issue`
- **Releases and labels:** no equivalent; `bb downloads` stores files, without tags or notes
- **Reopening a pull request:** a declined one has to be created again
- **Rerunning only failed steps:** `bb run rerun` starts the whole pipeline again
- **Auto-merge:** only through a merge queue, where one is set up
- **Writable deploy keys:** always read-only

Offered by Bitbucket, but not a bb command:

- **Pipeline runners:** use `bb api`; glab has `glab runner`
- **Changing branch restrictions:** `bb ruleset` only shows them, like `gh ruleset`; use `bb api` to change them
- **Custom aliases and extensions:** gh has both, glab has aliases
- **Browser login:** see below
- **Self-hosted servers:** bb is Cloud only, not Data Center; gh and glab support self-hosted instances

## How they behave

|                                  | bb                                          | gh                                       | glab                                                |
| -------------------------------- | ------------------------------------------- | ---------------------------------------- | --------------------------------------------------- |
| Login                            | API token                                   | Browser or token                         | Browser, device code or token                       |
| Token in the environment         | `BB_TOKEN`, with `BB_EMAIL` for API tokens  | `GH_TOKEN`                               | `GITLAB_TOKEN`                                      |
| Token storage                    | System keyring, else a plain-text file      | System keyring, else a plain-text file   | System keyring, else a plain-text file              |
| JSON output                      | `--json number,title`                       | `--json number,title`                    | `--output json` (every field)                       |
| JSON field names                 | gh's                                        | gh's own                                 | GitLab API's                                        |
| Filtering                        | `--jq`, `--template`                        | `--jq`, `--template`                     | `--jq`                                              |
| Several accounts                 | Chosen by workspace, else the active one    | The active one                           | One per host                                        |
| Pick another repository          | `-R` or `BB_REPO`                           | `-R` or `GH_REPO`                        | `-R` or `GITLAB_REPO`                               |
| Several remotes, in a terminal   | Asks once and remembers                     | Asks once and remembers                  | Asks once and remembers                             |
| Several remotes, in a script     | Stops with an error                         | Uses `upstream`, else `origin`           | Uses `upstream`, else `origin`                      |
| Usage data                       | None                                        | Sent unless turned off                   | Sent unless turned off                              |

- **Scripts from gh:** `--json` fields keep gh's names, so most scripts need only the command name changed; `bb api` returns Bitbucket's own format
- **Scripts from glab:** rename the fields too, such as `iid` to `number` and `source_branch` to `headRefName`
- **Default repository:** change it with `bb repo set-default` or `gh repo set-default`; glab keeps its choice in the clone's git config
