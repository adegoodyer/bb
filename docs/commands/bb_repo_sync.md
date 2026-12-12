## bb repo sync

Sync a repository

### Synopsis

Sync a branch of the local repository from its Bitbucket remote.

The source is the default repository for the current directory (see
`bb repo set-default`), or `--source`. The branch defaults to the source's main branch.
The local branch is fast-forwarded; `--force` resets it to the remote instead.

Bitbucket's API can't sync a fork with its parent, so only local syncing is supported.


```
bb repo sync [<destination-repository>] [flags]
```

### Examples

```
# Sync the local main branch from the default repository
$ bb repo sync

# Sync a specific branch from upstream, discarding local changes
$ bb repo sync --source acme/widgets --branch develop --force

```

### Options

```
  -b, --branch string   Branch to sync (default [default branch])
      --force           Hard reset the local branch to match the source repository
  -s, --source string   Source repository
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb repo](bb_repo.md)	 - Manage repositories

