## bb pr review

Add a review to a pull request

### Synopsis

Add a review to a pull request.

Without an argument, the pull request that belongs to the current branch is reviewed.

Bitbucket approvals and change requests can't carry text, so a body given with
`--approve` or `--request-changes` is posted as a comment.

`--undo` withdraws your approval or change request.


```
bb pr review [<number> | <url> | <branch>] [flags]
```

### Examples

```
# Approve the pull request of the current branch
$ bb pr review --approve

# Leave a review comment for the current branch
$ bb pr review --comment -b "interesting"

# Request changes on a specific pull request
$ bb pr review 123 -r -b "needs more ASCII art"

```

### Options

```
  -a, --approve           Approve pull request
  -b, --body string       Specify the body of a review
  -F, --body-file file    Read body text from file (use "-" to read from standard input)
  -c, --comment           Comment on a pull request
  -r, --request-changes   Request changes on a pull request
      --undo              Withdraw your approval or change request
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb pr](bb_pr.md)	 - Manage pull requests

