## bb pr ready

Mark a pull request as ready for review

### Synopsis

Mark a pull request as ready for review.

Without an argument, the pull request that belongs to the current branch
is marked as ready.

If supported by your plan, convert to draft with `--undo`.


```
bb pr ready [<number> | <url> | <branch>] [flags]
```

### Options

```
      --undo   Convert a pull request to "draft"
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb pr](bb_pr.md)	 - Manage pull requests

