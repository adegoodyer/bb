## bb pr comment

Add a comment to a pull request

### Synopsis

Add a comment to a Bitbucket pull request.

Without the body text supplied through flags, the command opens your editor
when running in a terminal.

Use `--file` to comment on a file the pull request changes, and `--line` for a line of
it, or a range such as 10:15. Lines are counted as the pull request leaves the file;
for lines it removed, use `--old-line`, counted as the file was before.


```
bb pr comment [<number> | <url> | <branch>] [flags]
```

### Examples

```
$ bb pr comment 13 --body "Hi from Bitbucket CLI"
$ bb pr comment 13 --file main.go --line 42 --body "Needs a test"
$ bb pr comment 13 --file main.go --line 10:15 --body "Extract this"
$ bb pr comment --edit-last --body "Fixed typo"
$ bb pr comment --delete-last --yes

```

### Options

```
  -b, --body text            The comment body text
  -F, --body-file file       Read body text from file (use "-" to read from standard input)
      --create-if-none       Create a new comment if no comments are found. Can be used only with --edit-last
      --delete-last          Delete the last comment of the current user
      --edit-last            Edit the last comment of the current user
  -e, --editor               Skip prompts and open the text editor to write the body in
      --file path            Comment on a path in the pull request's diff
      --line start:end       Comment on a line of --file, or a start:end range
      --old-line start:end   Comment on a line of --file that was removed, or a start:end range
  -w, --web                  Open the web browser to write the comment
      --yes                  Skip the delete confirmation prompt when --delete-last is provided
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb pr](bb_pr.md)	 - Manage pull requests

