## bb pr comment

Add a comment to a pull request

### Synopsis

Add a comment to a Bitbucket pull request.

Without the body text supplied through flags, the command opens your editor
when running in a terminal.


```
bb pr comment [<number> | <url> | <branch>] [flags]
```

### Examples

```
$ bb pr comment 13 --body "Hi from Bitbucket CLI"
$ bb pr comment --edit-last --body "Fixed typo"
$ bb pr comment --delete-last --yes

```

### Options

```
  -b, --body text        The comment body text
  -F, --body-file file   Read body text from file (use "-" to read from standard input)
      --create-if-none   Create a new comment if no comments are found. Can be used only with --edit-last
      --delete-last      Delete the last comment of the current user
      --edit-last        Edit the last comment of the current user
  -e, --editor           Skip prompts and open the text editor to write the body in
  -w, --web              Open the web browser to write the comment
      --yes              Skip the delete confirmation prompt when --delete-last is provided
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb pr](bb_pr.md)	 - Manage pull requests

