## bb pr task create

Add a task to a pull request

### Synopsis

Add a task to a pull request.

Without an argument, the pull request that belongs to the current branch is selected.
In a terminal, you are asked for the task if it isn't given.


```
bb pr task create [<number> | <url> | <branch>] [flags]
```

### Options

```
  -b, --body text        What there is to do, as text
  -F, --body-file file   Read body text from file (use "-" to read from standard input)
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb pr task](bb_pr_task.md)	 - Manage a pull request's tasks

