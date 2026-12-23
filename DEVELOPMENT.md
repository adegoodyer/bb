# Developing bb

## Prerequisites

- Go 1.27+ (version in `go.mod`)
- [Task](https://taskfile.dev) - `task` lists the available tasks
- git (the tests run it)
- `gh`, to compare behaviour
- Optional: goreleaser v2, for snapshot release builds
- Optional: Docker, to record the demo GIF

## Tasks

| Task         | Does                                                 |
| ------------ | ---------------------------------------------------- |
| `task build` | builds `./bb`, version stamped from `git describe`   |
| `task test`  | `go test ./...`                                      |
| `task lint`  | `go vet` + golangci-lint (same pinned version as CI) |
| `task docs`  | regenerates `docs/commands/` from scratch (removed commands leave no pages) |
| `task test:live` | live smoke tests against a throwaway repo (see Testing) |
| `task vuln`  | govulncheck: known vulnerabilities in dependencies and the Go toolchain |
| `task demo`  | records `docs/demo/demo.gif` with made-up data (see [docs/demo](docs/demo/README.md)) |

- Run locally: `task build && ./bb ...`
- On `PATH` (needed for completion and for running bb inside other repos): `go install .` -> `~/go/bin/bb`
  - Builds report version `dev`
- Single test: `go test ./pkg/cmd/repo/list/ -run TestListTTY -v`

## Layout

```
main.go                   # entry point, exit codes (0, 1, 2 cancel, 4 auth, 8 checks pending)
pkg/cmd/<group>/<sub>/    # one package per command: NewCmdX + Options + xRun
pkg/cmd/root/             # root command, gh-style help, help topics
pkg/cmd/factory/          # production Factory
pkg/cmd/pr/shared/        # find a PR (number/URL/branch), people lookup, checks summary
pkg/cmd/run/shared/       # find a run (build number/URL/uuid), status marks
pkg/cmd/pipevar/          # what `secret` and `variable` share: scopes, .env parsing
pkg/cmdutil/              # Factory, errors, --json flags, repo resolution, -R, completion, editor
pkg/cmdtest/              # test harness (fake streams, HTTP stubs, temp config, git helpers)
pkg/cmd/pr/prtest/        # PR fixtures (prtest.Setup, prtest.PR, prtest.Capture)
pkg/cmd/run/runtest/      # pipeline run and step fixtures
pkg/httpmock/             # HTTP stub registry
pkg/iostreams/            # TTY detection, colour scheme, pager
internal/bitbucket/       # API client, pagination, types, --json field mapping
internal/config/          # config.yml, hosts.yml, keyring
internal/git/             # git command wrapper
internal/bbrepo/          # WORKSPACE/REPO parsing, remote URL matching
internal/docgen/          # `task docs`
```

- Design and decisions: [docs/design.md](docs/design.md), [docs/adr/](docs/adr/README.md)
- Bitbucket's OpenAPI spec (`https://api.bitbucket.org/swagger.json`) lists every endpoint, its request body and its required scopes - check it before guessing

## Testing

- Built test-first: write a failing test, make it pass, then the next one
- Every test runs a command end to end through `root.NewCmdRoot` using `pkg/cmdtest`:
  - `cmdtest.New(t)` - buffers for stdin/stdout/stderr, non-TTY; `.TTY()` for terminal output
  - `e.HTTP.Register(httpmock.REST("GET", "repositories/acme/widgets"), httpmock.StringResponse(...))` - each stub must be used, otherwise the test fails
  - `e.Login(t, ...)` - stored credentials in a temp config dir and in-memory keyring
  - `e.Prompter.RegisterSelect(...)` - scripted answers to prompts
  - `e.Browser.URLs` - URLs opened by `--web`
  - `e.GitRepo(t, "origin <url>", ...)` - real git repo in a temp dir, then chdir into it
- Git is real, never mocked; `GIT_CONFIG_GLOBAL` points at a temp file, so tests never touch your git config
- `repo clone` tests redirect `bitbucket.org` URLs to local bare repos with `url.<path>.insteadOf`
- Check both terminal and piped output for any command that prints
- More helpers:
  - `cmdtest.RunArgs(cmd, args...)` - exact arguments, for values containing spaces
  - `e.IO.SetTerminalWidth(120)` - wide tables (the default 80 columns truncates)
  - `prtest.Capture(&body, resp)` - responder that records the request's JSON body
  - `httpmock.QueryMatcher(...)` - match query values; `""` asserts a parameter is absent
- No live API in unit tests or CI
- Live smoke tests: `test/live/` behind `//go:build live`, run with `task test:live`
  - `BB_LIVE_REPO`: the repository to test against; its name must contain `test` or `playground`
  - `BB_LIVE_USER`: an account your own `bb` is logged in to, whose stored token to use (or set `BB_TOKEN` and `BB_EMAIL`)
  - Both can be saved in `~/.config/bb-live/env` (`BB_LIVE_ENV` to move it), used when `BB_LIVE_REPO` isn't set
  - Token scopes: `read:user`, `read:workspace`, `read:repository`, `write:repository`, `admin:repository`, `read:pullrequest`, `write:pullrequest`, `read:pipeline`, `write:pipeline`, `admin:pipeline`, `read:ssh-key`, `write:ssh-key`, `delete:ssh-key` (all `:bitbucket`)
  - `BB_LIVE_ACCOUNT=1` adds steps beyond the repo: scratch repos and a fork in its workspace, snippets, SSH and GPG keys on the account
    - Extra scopes: `read:project`, `delete:repository`, `read:snippet`, `write:snippet`, `delete:snippet`, `read:gpg-key`, `write:gpg-key`, `delete:gpg-key`
    - Interactive prompts too (`TestPrompts`): bb runs in a pseudo-terminal, a script stands in for the editor, and a made-up account is active so bb has to choose the real one by workspace
    - Only for a test account: everything is named `bb-live-...` and cleaned up, but the steps act account-wide
  - `BB_LIVE_PAID_REPO` and `BB_LIVE_PAID_USER` add Downloads and snippets (`TestPaid`), which need a paid plan
    - Adds and deletes one file in the repository's Downloads and one private snippet in its workspace at a time; nothing else
  - Use a test account with no access to work workspaces: the token can change anything that account can reach
  - Uses env vars, so the stored login is untouched; config and git config are temporary
  - Touches only that repo: `bb-live-` branches, PRs (no default reviewers), downloads and deploy keys, `BB_LIVE_` variables, a restored description
  - Cleans up leftovers from earlier runs first
  - Each run leaves a merged and a closed PR and a `live-<date>.txt` file in the repo: Bitbucket can't delete PRs
  - Merges are skipped (PR closed instead) when the repo's merge checks block them

### Live verification

Last `task test:live` results; update after each run that changes the picture.

| Area | Status | Run |
| ---- | ------ | --- |
| Auth from `BB_TOKEN`, HTTPS clone through the credential helper | verified | 2026-12-13, free workspace |
| PRs: create, comment, edit, review, ready, diff, checks, status, list, close | verified | 2026-12-13, free workspace |
| `pr comment` on files, lines and ranges; `pr task list/create/resolve/reopen/delete` | verified | 2026-12-13, free workspace |
| `pr merge` (squash, delete branch) | verified | 2026-12-13, free workspace |
| Merge blocked by repo checks (messages) | verified | 2026-12-12, paid workspace |
| Variables and secrets (set, update, get, list, delete) | verified | 2026-12-13, free workspace |
| Pipelines: `workflow list/run/view`, `run list/view/cancel/watch/rerun`, `run list --created` | verified | 2026-12-13, free workspace |
| `schedule list/create/enable/disable/delete`, and a schedule starting its run on time | verified | 2026-12-13, free workspace |
| `cache list`, `repo edit`, `search repos` | verified | 2026-12-13, free workspace |
| `repo deploy-key add/list/delete` | verified | 2026-12-13, free workspace |
| `repo create/edit/rename/delete`, `repo fork` (waits for the fork) | verified | 2026-12-13, free workspace |
| `ruleset list/view/check` | verified | 2026-12-13, free workspace |
| `ssh-key add/list/delete` | verified | 2026-12-13, free workspace |
| `gpg-key add/list/delete` | verified | 2026-12-13, free workspace |
| `downloads`, `gist`, including prompts (free plans return 402) | verified | 2026-12-13, paid workspace |
| Interactive prompts: `auth`, `repo`, `pr`, `run`, `workflow run`, `secret`/`variable set`, `ssh-key delete` | verified | 2026-12-13, free workspace |
| Account chosen by workspace (API and git) | verified | 2026-12-13, free workspace |

- In `TestLive`, pipelines skip without `bitbucket-pipelines.yml` (a `custom: slow` pipeline that sleeps); downloads and snippets skip on 402

### Gotchas

- go-gh's piped table printer writes each row as it's added, not on `Render` - handle `--json` before adding rows
- Bitbucket list endpoints omit some fields (PR reviewers and participants) - fetch the full object when you need them
  - Snippet lists omit files, but return them with `fields=+values.files.*`
- `/src/{ref}` fails for a branch or tag name with a slash - use `GetFile` or `srcPath`, which look up the commit
- Branch restriction patterns: `*` matches slashes too, and is the only wildcard; `/branch-restrictions` leaves out those inherited from the project
- Inline comments: Bitbucket accepts files and lines that aren't in the diff - check with `DiffLines`
- Schedules: Bitbucket accepts pipelines and branches that don't exist, ignores variables, and updates only `enabled`; the list lags a few seconds behind changes
- `git remote -v` shows URLs after `insteadOf` rewriting; remote detection checks the stored URL too
- Pipeline variable lists lag a few seconds behind writes - create first and update on `409`, retry lookups by name
- Credentials go only to `https://api.bitbucket.org` and `https://bitbucket.org` (`AuthTransport`): Bitbucket redirects downloads and some content to other hosts
- Flag help comes from `cmdutil.FlagUsages`, not pflag's `FlagUsages`, whose layout changes between releases; `task docs` reformats cobra/doc's flag blocks the same way ([ADR 0015](docs/adr/0015-flag-help-formatted-in-bb.md))
- Mergeability checks carry `type` and `check.kind`, not `key` - stub fixtures must use the real shapes
- Deliberate differences from gh go in the design doc's command mappings

## Matching gh

- Check gh's real behaviour before building a command: `gh <cmd> --help` and its actual output (terminal and piped)
- Copy gh's flag names, messages, output layout and exit codes; record deliberate differences in the design doc
- `--json` field names follow gh ([ADR 0003](docs/adr/0003-gh-compatible-json-fields.md))
- Check Bitbucket API facts against Atlassian's docs, not memory

## Before committing

```sh
task test && task lint && task docs
```

- Commit regenerated `docs/commands/` with the change that caused it
- Start commit subjects with `Add`, `Fix` or `Bump` where they fit: release notes group commits by these words, and by mentions of docs, README or ADR

## CI and releases

- CI (`.github/workflows/ci.yml`): vet, `go test -race`, golangci-lint on pushes to `master` and on PRs
- govulncheck (`.github/workflows/govulncheck.yml`): on pushes, PRs and weekly, since new advisories appear without code changes
  - A finding in the standard library means bumping the `go` line in `go.mod`, which release builds use
- Dependabot (`.github/dependabot.yml`): weekly grouped PRs for Go modules and GitHub Actions
- Release: push a `v*` tag -> goreleaser builds linux/darwin/windows binaries into a GitHub release
  - Commit and merge first, then tag the merged commit
  - Never move or recreate a pushed tag: Go's module proxy and checksum database keep the first version they see; release a new patch version instead See [ADR 0013](docs/adr/0013-never-move-a-pushed-tag.md)
- Release notes: generated from commit subjects since the previous tag, grouped in `.goreleaser.yaml`
- Local release dry run: `goreleaser release --snapshot --clean --skip=publish` (output in `dist/`)
- `go install github.com/adegoodyer/bb@<version>` builds report the module version; local builds report `dev`
