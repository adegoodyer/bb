## bb pr checks

Show CI status for a single pull request

### Synopsis

Show the build statuses reported for a pull request's latest commit.

Without an argument, the pull request that belongs to the current branch
is selected.

Exits with code 1 if a check failed and 8 if checks are still pending.


```
bb pr checks [<number> | <url> | <branch>] [flags]
```

### Options

```
      --fail-fast         Exit watch mode on first check failure
  -i, --interval int      Refresh interval in seconds in watch mode (default 10)
  -q, --jq expression     Filter JSON output using a jq expression
      --json fields       Output JSON with the specified fields
  -t, --template string   Format JSON output using a Go template; see "bb help formatting"
      --watch             Watch checks until they finish
  -w, --web               Open the web browser to show details about checks
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb pr](bb_pr.md)	 - Manage pull requests

