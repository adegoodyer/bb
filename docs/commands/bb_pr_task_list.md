## bb pr task list

List the tasks on a pull request

### Synopsis

List the tasks on a pull request, oldest first.

Without an argument, the pull request that belongs to the current branch is selected.


```
bb pr task list [<number> | <url> | <branch>] [flags]
```

### Aliases

```
bb pr task ls
```

### Options

```
  -q, --jq expression     Filter JSON output using a jq expression
      --json fields       Output JSON with the specified fields
  -s, --state string      Filter by state: {unresolved|resolved|all} (default "all")
  -t, --template string   Format JSON output using a Go template; see "bb help formatting"
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb pr task](bb_pr_task.md)	 - Manage a pull request's tasks

