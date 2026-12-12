# Developing bb

## Prerequisites

- Go 1.27+ (version in `go.mod`)
- [Task](https://taskfile.dev) - `task` lists the available tasks
- git (the tests run it)
- `gh`, to compare behaviour
- Optional: goreleaser v2, for snapshot release builds

## Tasks

| Task         | Does                                                 |
| ------------ | ---------------------------------------------------- |
| `task build` | builds `./bb`, version stamped from `git describe`   |
| `task test`  | `go test ./...`                                      |
| `task lint`  | `go vet` + golangci-lint (same pinned version as CI) |
| `task docs`  | regenerates `docs/commands/` from the cobra commands |

- Run locally: `task build && ./bb ...`
- On `PATH` (needed for completion and for running bb inside other repos): `go install .` -> `~/go/bin/bb`
  - Builds report version `dev`
- Single test: `go test ./pkg/cmd/repo/list/ -run TestListTTY -v`

## Layout

```
main.go                   # entry point, exit codes
pkg/cmd/<group>/<sub>/    # one package per command: NewCmdX + Options + xRun
pkg/cmd/root/             # root command, gh-style help
pkg/cmd/factory/          # production Factory
pkg/cmdutil/              # Factory, errors, --json flags, repo resolution, -R
pkg/cmdtest/              # test harness (fake streams, HTTP stubs, temp config, git helpers)
pkg/httpmock/             # HTTP stub registry
pkg/iostreams/            # TTY detection, colour scheme
internal/bitbucket/       # API client, pagination, types, --json field mapping
internal/config/          # config.yml, hosts.yml, keyring
internal/git/             # git command wrapper
internal/bbrepo/          # WORKSPACE/REPO parsing, remote URL matching
internal/docgen/          # `task docs`
```

- Design and decisions: [docs/design.md](docs/design.md), [docs/adr/](docs/adr/)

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
- No live API in tests or CI; check against a real workspace by hand (`./bb ...`) before calling a step done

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

## CI and releases

- CI (`.github/workflows/ci.yml`): vet, `go test -race`, golangci-lint on pushes to `master` and on PRs
- Release: push a `v*` tag -> goreleaser builds linux/darwin/windows binaries into a GitHub release
- Local release dry run: `goreleaser build --snapshot --clean --single-target`
