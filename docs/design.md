# bb design

`gh`-compatible CLI for Bitbucket Cloud.

## Scope

- Bitbucket Cloud only (`api.bitbucket.org/2.0`) - see [ADR 0001](adr/0001-bitbucket-cloud-only.md)
- API calls go through an interface, so Data Center could be added later

| gh group                                                                                                      | Bitbucket                                                | Release |
| ------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------- | ------- |
| `auth`, `config`, `completion`, `api`, `browse`, `status`                                                     | direct                                                   | v1      |
| `repo` (list, view, clone, create, fork, delete, set-default, edit)                                           | direct                                                   | v1      |
| `pr` (list, view, create, checkout, diff, merge, close, reopen, review, comment, edit, status, checks, ready) | close = decline, checks = commit statuses, ready = draft | v1      |
| `run`, `workflow`                                                                                             | Pipelines                                                | v2      |
| `secret`, `variable`                                                                                          | pipeline variables (secured / plain)                     | v2      |
| `cache`                                                                                                       | Pipelines caches                                         | v2      |
| `ruleset`                                                                                                     | branch restrictions, view only                           | v3      |
| `schedule` (as in glab)                                                                                       | Pipelines schedules                                      | v2      |
| `issue` | removed by Atlassian (2026-08-20) - hidden command explains | never |
| `gist`                                                                                                        | Snippets                                                 | v2      |
| `ssh-key`, `search`, `org` (workspace)                                                                        | partial                                                  | v3      |
| `release`, `label`, `project`, `codespace`, `discussion`, `attestation`                                       | none                                                     | never   |
| `alias`, `extension`                                                                                          | n/a                                                      | later   |

## Data model

bb keeps your settings and your logins. Everything else belongs to Bitbucket: bb reads it for each command and saves no copy, so there is no cache to go stale.

### What bb stores

The two files are in `~/.config/bb` (`$XDG_CONFIG_HOME/bb` when that's set or the folder in `BB_CONFIG_DIR`) and only your user can read them:

| Where | Holds |
| --- | --- |
| `config.yml` | `git_protocol` (`https` or `ssh`), `editor`, `prompt` (`enabled` or `disabled`), `pager`, `browser`; `default_workspace` only when not logged in. Managed with `bb config get/set/list` |
| `hosts.yml` | under `bitbucket.org`: `active` (the account in use) and `accounts`, a list with an entry for each login |
| OS keyring | each account's token, under the service `bb:bitbucket.org` and the account's email |
| a repository's git config | `remote.<name>.bb-resolved`, which marks the remote chosen with `bb repo set-default` |
| your global git config | the credential helper and `useHttpPath` for `https://bitbucket.org`, written by `bb auth setup-git` |

Each account in `hosts.yml` has these fields:

| Field | Type | Meaning |
| --- | --- | --- |
| `email` | text | identifies the account, ignoring case, because Bitbucket nicknames aren't unique |
| `user` | text | the nickname, for display |
| `workspaces` | list of slugs | the workspaces it belongs to, as of the last `login` or `auth status`. bb picks the account for a command from these |
| `default_workspace` | slug | used when a command names no workspace |
| `token` | text | only when the keyring couldn't be used or `login` was told not to use it |
| `keyring_user` | text | only for logins made by v0.9.0 or earlier, whose token is stored under the nickname |

`BB_TOKEN` and `BB_EMAIL` are used instead of a stored login and are never saved.

### What bb reads from Bitbucket

These are the main objects behind the commands. Their types are in `internal/bitbucket` and hold only the fields bb uses:

| Object | Identified by | Belongs to |
| --- | --- | --- |
| workspace | slug | - |
| repository | `workspace/slug` | a workspace and one of its projects |
| pull request | number | the destination repository; its source can be a fork |
| comment, task | number | a pull request |
| commit status | key | a commit |
| pipeline (gh's run) | build number or UUID | a repository |
| pipeline variable (gh's secret or variable) | name | a repository, a workspace or a deployment environment. `secured` decides whether it's a secret |
| pipeline schedule | UUID | a repository |
| branch restriction (gh's ruleset) | number | a repository, for a branch pattern or a branch type |
| person | UUID | - |

`--json` uses gh's field names for these where gh has an equivalent - see [ADR 0003](adr/0003-gh-compatible-json-fields.md).

## Matching gh

- Command and flag names follow gh - see [ADR 0004](adr/0004-gh-names-with-bitbucket-aliases.md)
- Output differs by terminal: tables with colour when interactive; tab-separated with no colour when piped
- `--json fields`, `--jq`, `--template`, using gh's field names - see [ADR 0003](adr/0003-gh-compatible-json-fields.md)
- Exit codes: 0 ok, 1 error, 2 cancelled, 4 auth required
- Interactive prompts when flags are missing (terminal only)
- `--web` opens bitbucket.org
- Env vars: `BB_TOKEN`, `BB_EMAIL`, `BB_REPO`, `BB_WORKSPACE`, `BB_CONFIG_DIR`, `BB_PAGER`, `BB_EDITOR`, `BB_BROWSER`, `NO_COLOR`
- No update-available notice, no telemetry - see [ADR 0011](adr/0011-no-telemetry-or-update-notice.md)

## Auth

- `bb auth login`: email + Atlassian API token (prompted, or `--email` + `--with-token` on stdin); access tokens only via `BB_TOKEN`
- Basic auth with `email:token`; `BB_TOKEN` alone is sent as a Bearer token (repo, project or workspace access token)
- `bb auth setup-git` + hidden `bb auth git-credential`: git credential helper for HTTPS (username `x-bitbucket-api-token-auth`, or `x-token-auth` for access tokens) - built in step 4
- OAuth browser flow: later (needs an embedded OAuth consumer and a localhost callback; Bitbucket has no device flow) - see [ADR 0008](adr/0008-email-and-api-token-login.md)
- Several accounts, keyed by email, one active: `login` adds, `switch` changes, `logout`/`token --user` pick one - see [ADR 0006](adr/0006-several-accounts.md)
  - A command uses the account that belongs to its workspace, preferring the active one; gh always uses the active one
  - Membership is recorded by `login` and refreshed by `status`
  - Commands pass their workspace to `Factory.HttpClient`; `""` means the active account (`ssh-key`, `gpg-key`, `org`)
  - `setup-git` sets `useHttpPath`, so git tells the credential helper which repository it wants
  - `switch` and `logout` show `nickname (email)`; `status` adds an `Email` line and prints failures to stdout
- Token stored in the OS keyring (`zalando/go-keyring`); if unavailable, plain text in `hosts.yml` (0600) with a warning - see [ADR 0009](adr/0009-keyring-with-file-fallback.md)
- `login` fetches your workspaces: one -> saved as the account's `default_workspace`; several -> prompts you to pick

## Repo resolution

1. `-R [workspace/]repo` (bare repo uses the default workspace)
2. `BB_REPO`
3. bitbucket.org git remotes (SSH + HTTPS), preferring `remote.<name>.bb-resolved`
4. Several matches and none marked -> prompt (terminal) or error pointing to `bb repo set-default`

## Command mappings

- `pr merge`
  - `--merge` -> `merge_commit`, `--squash` -> `squash`, `--rebase` -> `rebase_fast_forward`
  - `--strategy <bitbucket-name>` for `fast_forward`, `squash_fast_forward`, `rebase_merge`
  - `--delete-branch` -> `close_source_branch`
  - Only strategies in the destination branch's `merge_strategies` are allowed
  - No flag, in a terminal -> prompt with the branch's strategies, its default preselected; piped -> error (as gh)
  - Blocking `mergeability/checks` stop the merge; a 202 is polled via task-status
  - Merge queues: the merge endpoint queues automatically; `--disable-auto` removes from the queue
  - `--auto` errors: the API has no auto-merge outside merge queues; `--admin`, `--author-email` dropped
- `pr close`: decline; `-d` deletes the remote branch (not for forks) and the local one
- `pr reopen`: errors with how to recreate - Bitbucket can't reopen declined PRs
- `pr comment --file/--line/--old-line`: gh can't comment on lines, so named as in glab; checks that the file and lines are in the diff, as Bitbucket doesn't
- `pr task`: no gh equivalent; Bitbucket's pull request tasks
- `pr review`: `--approve`, `--request-changes`, `--comment`; a body is posted as a comment (approvals have no text); extra `--undo` withdraws yours
- `pr ready`: sets `draft`; `--undo` back to draft
- `pr checks`: commit statuses; exit 1 if any failed, 8 if pending (as gh); `--json` always exits 0; no `--required`
- `pr status`: current branch (skipped with `-R`/`BB_REPO`), created by you, review requested; 10 per section
- `pr create`: default reviewers added unless `--no-default-reviewers`
- People in flags (`--reviewer`, `--author`)
  - `@me` -> `/user`
  - nickname, display name or `{account-uuid}`, matched against workspace members
  - more than one match -> error listing the candidates
- `pr list`: `--state closed` includes merged (as gh); `all` lists every state explicitly (Bitbucket defaults to open only); `-S` searches title and description
- `pr view`: piped output drops gh's labels/assignees/projects/milestone/auto-merge lines; no commit count
- `pr create`
  - Pushes an unpushed branch to the base repo's remote (asks when several remotes could take it); `--head` skips pushing
  - Interactive: title, body (editor or skip), then Submit / Submit as draft / Continue in browser / Cancel - no "Add metadata" step
  - `--dry-run` doesn't push (gh may)
  - Default reviewers added by bb (the API doesn't), author excluded
- `pr checkout`: fork PRs fetched from the fork URL with `branch.<name>.remote` set for `git pull`; a fork branch named like the base repo's main branch becomes `<workspace>-<branch>`
- `repo create`: only flags you set are sent (Bitbucket defaults otherwise); no gitignore/license/README/template (API can't)
- `repo fork`: `--workspace` (alias `--org`); `--remote` renames `origin` to `upstream` and makes it the default
- `repo delete`: type the repo name to confirm; `--yes` when piped
- `repo edit`: description, website, visibility, default branch, fork policy, language, project
- `repo rename`: Bitbucket derives the new slug from the name; bb reports the returned slug, updates the matching remote (keeping HTTPS/SSH) unless `-R` was given, and warns that other clones and links may need updating
- `repo deploy-key`: always read-only in Bitbucket, so `--allow-write` errors; TYPE is always `read-only`; listing needs `admin:repository`; adding also needs `write:ssh-key` (confirmed from Bitbucket's 403, not in its published spec); project-level deploy keys not supported
- `pr checkout --worktree`: not added - gh has no such flag; use `git worktree add` then `bb pr checkout`
- `run` (alias `pipeline`): runs identified by build number (tries `/pipelines/<n>`, falls back to searching recent runs), URL or uuid; PIPELINE/TRIGGER columns replace gh's WORKFLOW/EVENT; no TITLE (no commit message in the API)
- `run list --created`: gh's date syntax, filtered by bb because the API only matches an exact time; an invalid date is an error (gh lists nothing)
- `run rerun` starts a new run with the original target; `--failed`, `run delete` and `run download` aren't possible with the API
- `workflow`: the pipelines in `bitbucket-pipelines.yml`; `run` triggers custom pipelines only, prompting for declared variables; no `enable`/`disable` (only a repo-wide switch exists)
- `secret`/`variable`: one store (pipeline variables) split by `secured`; levels repo / `--workspace` (alias `--org`) / `--env`; no UPDATED column (not recorded); `secret set` secures an existing plain variable, `variable set` refuses an existing secret (can't un-secure)
- `schedule`: no gh equivalent (GitHub keeps schedules in the workflow file), so named as in glab; ordinary cron is converted to and from Bitbucket's Quartz; `enable`/`disable` as that's all the API can change; checks the pipeline exists, as Bitbucket doesn't - see [ADR 0017](adr/0017-glab-names-for-commands-gh-lacks.md)
- `ruleset`: branch restrictions, grouped by pattern or branch type as in Bitbucket's settings; named by those, as there are no IDs for a group; rules are in words, with the API's names in `--json`; says what the API can't show (rules inherited from the project) and when merge checks only warn
- `cache`: no ACCESSED column or `--sort last_accessed_at` (not recorded); delete by key removes every version
- `gist` (alias `snippet`): Bitbucket Snippets in your default workspace (`--workspace` to change); messages keep gh's "gist" wording; `rename` deletes and re-adds in one request (no rename API); private by default, as gh's secret gists
- `ssh-key`/`gpg-key`: under `/users/{uuid}`; SSH keys are authentication-only (no `--type signing`); LAST USED column added
- `org` (alias `workspace`): `list` only, default workspace marked
- `search code`: Bitbucket code search (`POST /workspaces/{ws}/codesearch`, cursor paging); `--language`, `--extension`, `--filename`, `-R`; no `--size`/`--owner`/`--match`/`--web`
- `search repos`/`search prs`: BBQL name/title and description match; PRs across a workspace only by author (default `@me`) or every PR with `-R`; `search commits` (no API) and `search issues` (removed) explain instead
- Issues and wikis: Bitbucket Cloud removed both on 2026-08-20; `bb issue` and `browse --wiki` explain instead of failing with 410 - see [ADR 0005](adr/0005-removed-issues-and-wikis.md)
- `repo sync`: local only - Bitbucket's API can't sync a fork
- `browse`: `-a` Pipelines, `-r` Downloads, `-p` project page
- `downloads` (alias `download`): Bitbucket-only, for the repository's Downloads; not mapped to gh's `release` because Downloads has no tags, notes or drafts; see [ADR 0016](adr/0016-downloads-as-own-command.md)
  - `upload` refuses to replace a file of the same name without `--clobber` (Bitbucket replaces silently)
  - `get` follows gh's `release download` flags: `-p`, `-D`, `-O`, `--clobber`, `--skip-existing`; picker in a terminal
  - Files are fetched through Bitbucket's redirect to file storage; credentials are only ever sent to api.bitbucket.org and bitbucket.org; see [ADR 0014](adr/0014-credentials-only-to-bitbucket-hosts.md)
- `status`: your PRs across the workspace (one call) + review requests in the N most recently updated repos
- Missing token scopes: 403s name the missing scopes and how to fix them
- Completion: `completion -s <shell>` (else `$SHELL`); values for fixed choices, local branches, repos (one page) and open PRs, 2s timeout
- Help topics: `environment`, `exit-codes`, `formatting`, `reference`
- Pager (`BB_PAGER` > `pager` config > `PAGER`) for `pr view` and `pr diff` in a terminal
- `repo create`
  - `--project KEY`; if omitted, the workspace default (prompts in a terminal)
  - `--public` / `--private` -> `is_private`; `--internal` errors
- `api`
  - Paths relative to `https://api.bitbucket.org/2.0/`
  - Placeholders `{workspace}` (alias `{owner}`), `{repo}`, `{branch}` (with repo resolution, step 4)
  - `-X`, `-f`/`-F`, `-H`, `--input`, `--jq`, `--template`, `-i`
  - `--paginate` follows `next` links and joins `values`; `--slurp`
  - No `graphql`

## Code layout

Follows cli/cli, using go-gh for output - see [ADR 0002](adr/0002-scratch-build-on-go-gh.md).

```
main.go                   # go install github.com/adegoodyer/bb@latest
pkg/cmd/<group>/<sub>/    # one package per command, Options struct + run func
pkg/cmdutil/              # factory, json flags, errors
pkg/iostreams/            # TTY detection, colour, pager
internal/bitbucket/       # hand-written client, pagination, error decoding
internal/config/          # config.yml, hosts.yml, keyring
internal/git/             # remotes, bb-resolved
docs/commands/            # generated by `task docs` (cobra/doc)
```

- Hand-written API client: only the endpoints bb calls, no OpenAPI codegen - see [ADR 0007](adr/0007-hand-written-api-client.md)
- Code copied from cli/cli keeps its MIT notice

## Testing and release

- Built test-first
- HTTP stub registry (like cli/cli `httpmock`) + fake IOStreams; every command tested in both terminal and piped modes
- No live API in CI; optional smoke tests behind `//go:build live` against a test workspace - see [ADR 0010](adr/0010-stubbed-tests-and-opt-in-live-tests.md)
- GitHub Actions: `go test`, `go vet`, golangci-lint
- goreleaser on `v*` tags
- Homebrew tap `adegoodyer/tap/bb`: deferred (2026-12-12) - needs a `homebrew-tap` repo, a `brews:` block in `.goreleaser.yaml` and a token secret for goreleaser to push the formula - see [ADR 0012](adr/0012-homebrew-tap-deferred.md)
- MIT licence

## Naming

- Binary `bb` clashes with babashka; noted in the README; no Homebrew core formula

## Build order

1. Skeleton: root command, iostreams, config, `--version`, CI, goreleaser
2. `auth login/status/logout/token`, API client + pagination
3. `api` (literal paths; placeholders arrive in step 4)
4. Repo resolution, `repo view/list/clone/set-default`
5. `pr list/view/create/checkout/diff`
6. `pr merge/close/reopen/review/comment/edit/ready/checks/status`
7. Remaining `repo`, `browse`, `status`, `completion`

Steps 1-3 end with logging in and running `bb api` against a real workspace.
