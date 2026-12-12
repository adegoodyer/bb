# Contributing to bb

Bug reports, feature requests and pull requests are welcome.

## Before you start

- Search [existing issues](https://github.com/adegoodyer/bb/issues) first
- For a new command or a change in behaviour, open an issue to agree the design before writing code
- Security problems: follow [SECURITY.md](SECURITY.md), not a public issue

## Guidelines

- bb copies `gh`'s commands, flags, output and `--json` field names - check `gh`'s real behaviour first
- Deliberate differences from `gh` go in the [design document](docs/design.md)
- Bitbucket Cloud only; no Data Center or Server support
- Write tests first, at the command level - see [DEVELOPMENT.md](DEVELOPMENT.md#testing)

## Pull requests

- One change per pull request, on a branch named `<type>/<description>` (e.g. `fix/pr-merge-message`)
- Commit subjects: one line, imperative, describing what changed (e.g. `Add repo rename command`)
- Before pushing:

  ```sh
  task test && task lint && task docs
  ```

- `task docs` output (`docs/commands/`) is committed with the change

## Licence

Contributions are accepted under the [MIT licence](LICENSE).
