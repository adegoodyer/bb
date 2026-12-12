## bb pr edit

Edit a pull request

### Synopsis

Edit a pull request.

Without an argument, the pull request that belongs to the current branch
is selected. Reviewers can be given by nickname, display name or {uuid}.


```
bb pr edit [<number> | <url> | <branch>] [flags]
```

### Examples

```
$ bb pr edit 23 --title "I found a bug" --body "Nothing works"
$ bb pr edit 23 --add-reviewer monalisa --remove-reviewer "Octo Cat"
$ bb pr edit 23 --base develop

```

### Options

```
      --add-reviewer strings      Add reviewers by nickname, display name or {uuid}
  -B, --base branch               Change the base branch for this pull request
  -b, --body string               Set the new body.
  -F, --body-file file            Read body text from file (use "-" to read from standard input)
      --remove-reviewer strings   Remove reviewers by nickname, display name or {uuid}
  -t, --title string              Set the new title.
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb pr](bb_pr.md)	 - Manage pull requests

