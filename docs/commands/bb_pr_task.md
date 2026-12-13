## bb pr task

Manage a pull request's tasks

### Synopsis

Work with the tasks on a pull request: things to do before it's merged.

A repository can be set to block merging while there are unresolved tasks.


### Examples

```
$ bb pr task create 13 --body "Add a test"
$ bb pr task list 13
$ bb pr task resolve 13 78161391

```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb pr](bb_pr.md)	 - Manage pull requests
* [bb pr task create](bb_pr_task_create.md)	 - Add a task to a pull request
* [bb pr task delete](bb_pr_task_delete.md)	 - Delete a task from a pull request
* [bb pr task list](bb_pr_task_list.md)	 - List the tasks on a pull request
* [bb pr task reopen](bb_pr_task_reopen.md)	 - Mark a pull request's task as not done
* [bb pr task resolve](bb_pr_task_resolve.md)	 - Mark a pull request's task as done

