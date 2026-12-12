## bb pr diff

View changes in a pull request

### Synopsis

View changes in a pull request.

Without an argument, the pull request that belongs to the current branch
is selected.

With `--web` flag, open the pull request diff in a web browser instead.


```
bb pr diff [<number> | <url> | <branch>] [flags]
```

### Examples

```
# See diff for current branch
$ bb pr diff

# See diff for a specific PR
$ bb pr diff 123

# Exclude files from diff output
$ bb pr diff --exclude '*.yml' --exclude 'generated/*'

```

### Options

```
      --color string       Use color in diff output: {always|never|auto} (default "auto")
  -e, --exclude patterns   Exclude files matching glob patterns from the diff
      --name-only          Display only names of changed files
      --patch              Display diff in patch format
  -w, --web                Open the pull request diff in the browser
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb pr](bb_pr.md)	 - Manage pull requests

