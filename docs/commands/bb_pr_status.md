## bb pr status

Show status of relevant pull requests

### Synopsis

Show the pull request for the current branch, open pull requests you created,
and open pull requests where you are a reviewer.


```
bb pr status [flags]
```

### Options

```
  -c, --conflict-status   Display the merge conflict status of each pull request
  -q, --jq expression     Filter JSON output using a jq expression
      --json fields       Output JSON with the specified fields
  -t, --template string   Format JSON output using a Go template; see "bb help formatting"
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb pr](bb_pr.md)	 - Manage pull requests

