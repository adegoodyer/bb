## bb pr close

Close a pull request

### Synopsis

Close (decline) a pull request.

Bitbucket can't reopen a declined pull request; a new one has to be created.


```
bb pr close {<number> | <url> | <branch>} [flags]
```

### Options

```
  -c, --comment string   Leave a closing comment
  -d, --delete-branch    Delete the local and remote branch after close
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb pr](bb_pr.md)	 - Manage pull requests

