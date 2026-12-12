## bb repo rename

Rename a repository

### Synopsis

Rename a Bitbucket repository.

By default, the current repository is renamed and its git remote updated.
Otherwise, the repository specified with --repo is renamed.

Bitbucket derives the repository's URL slug from the new name.
Renaming requires the admin:repository:bitbucket scope.


```
bb repo rename [<new-name>] [flags]
```

### Examples

```
$ bb repo rename gadgets
$ bb repo rename gadgets -R acme/widgets --yes

```

### Options

```
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
  -y, --yes                     Skip the confirmation prompt
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb repo](bb_repo.md)	 - Manage repositories

