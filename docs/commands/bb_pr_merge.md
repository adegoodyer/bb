## bb pr merge

Merge a pull request

### Synopsis

Merge a pull request on Bitbucket.

Without an argument, the pull request that belongs to the current branch
is selected.

`--merge`, `--squash` and `--rebase` use Bitbucket's merge_commit, squash and
rebase_fast_forward strategies. Use `--strategy` for fast_forward, squash_fast_forward or
rebase_merge. Only the strategies allowed on the destination branch can be used.

If the destination branch has a merge queue, the pull request is added to the queue.
Remove it again with `--disable-auto`.


```
bb pr merge [<number> | <url> | <branch>] [flags]
```

### Options

```
      --auto                    Not supported by Bitbucket; see the description
  -b, --body text               Body text for the merge commit
  -F, --body-file file          Read body text from file (use "-" to read from standard input)
  -d, --delete-branch           Delete the local and remote branch after merge
      --disable-auto            Remove the pull request from the merge queue
      --match-head-commit SHA   Commit SHA that the pull request head must match to allow merge
  -m, --merge                   Merge the commits with the base branch (merge_commit)
  -r, --rebase                  Rebase the commits onto the base branch (rebase_fast_forward)
  -s, --squash                  Squash the commits into one commit and merge it into the base branch
      --strategy string         Bitbucket merge strategy: {merge_commit|squash|fast_forward|squash_fast_forward|rebase_fast_forward|rebase_merge}
  -t, --subject text            Subject text for the merge commit
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb pr](bb_pr.md)	 - Manage pull requests

