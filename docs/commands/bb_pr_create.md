## bb pr create

Create a pull request

### Synopsis

Create a pull request on Bitbucket.

When the current branch isn't fully pushed to a git remote, bb pushes it first. If
several remotes could take it, you are asked which one to use. Use `--head` to
skip pushing and use a branch that already exists on Bitbucket.

The base branch defaults to the repository's main branch; change it with `--base`.

`--fill` takes the title and description from the commits on the branch: with one
commit, its subject and body; with several, the branch name and a list of subjects.

The repository's default reviewers are added, as on bitbucket.org, unless
`--no-default-reviewers` is used. The author is never added as a reviewer.


```
bb pr create [flags]
```

### Aliases

```
bb pr new
```

### Examples

```
$ bb pr create --title "The bug is fixed" --body "Everything works again"
$ bb pr create --reviewer monalisa --reviewer "Octo Cat"
$ bb pr create --base develop --head monalisa:feature
$ bb pr create --fill --draft

```

### Options

```
  -B, --base branch            The branch into which you want your code merged
  -b, --body string            Body for the pull request
  -F, --body-file file         Read body text from file (use "-" to read from standard input)
      --close-source-branch    Delete the source branch when the pull request is merged
  -d, --draft                  Mark pull request as a draft
      --dry-run                Print details instead of creating the PR
  -e, --editor                 Skip prompts and open the text editor to write the title and body in. The first line is the title and the remaining text is the body.
  -f, --fill                   Use commit info for title and body
      --fill-first             Use first commit info for title and body
      --fill-verbose           Use commits msg+body for description
  -H, --head branch            The branch that contains commits for your pull request (default [current branch])
      --no-default-reviewers   Do not add the repository's default reviewers
  -r, --reviewer strings       Request reviews from people by nickname, display name or {uuid}
  -t, --title string           Title for the pull request
  -w, --web                    Open the web browser to create a pull request
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb pr](bb_pr.md)	 - Manage pull requests

