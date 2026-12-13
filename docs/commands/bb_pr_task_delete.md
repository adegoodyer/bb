## bb pr task delete

Delete a task from a pull request

### Synopsis

Delete a task from a pull request.

Task IDs are shown by `bb pr task list`. Given only a task ID, the pull request that
belongs to the current branch is used. Without a task ID, you are asked to pick a task.

```
bb pr task delete [<number> | <url> | <branch>] [<task-id>] [flags]
```

### Options

```
  -y, --yes   Skip the confirmation prompt
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb pr task](bb_pr_task.md)	 - Manage a pull request's tasks

