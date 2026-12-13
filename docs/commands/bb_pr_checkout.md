## bb pr checkout

Check out a pull request in git

### Synopsis

Check out a pull request in git.

Pull requests from forks are fetched from the fork's URL, and the local branch is
set up so that `git pull` fetches new commits from the fork.


```
bb pr checkout [<number> | <url> | <branch>] [flags]
```

### Aliases

```
bb pr co
```

### Examples

```
# Check out a PR by number
$ bb pr checkout 32

# Check out a specific PR into a branch of your choice
$ bb pr checkout 32 --branch review-32

```

### Options

```
  -b, --branch string        Local branch name to use (default [the name of the head branch])
      --detach               Checkout PR with a detached HEAD
  -f, --force                Reset the existing local branch to the latest state of the pull request
      --recurse-submodules   Update all submodules after checkout
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb pr](bb_pr.md)	 - Manage pull requests

