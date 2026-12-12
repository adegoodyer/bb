## bb repo set-default

Configure default repository for this directory

### Synopsis

This command sets the default remote repository to use when querying the
Bitbucket API for the locally cloned repository.

bb uses the default repository for things like viewing and creating pull requests.

The repository can be given as WORKSPACE/REPO or as the name of a git remote.


```
bb repo set-default [<repository>] [flags]
```

### Examples

```
# Interactively select a default repository
$ bb repo set-default

# Set a repository explicitly
$ bb repo set-default acme/widgets

# Set a repository using a git remote name
$ bb repo set-default upstream

# View the current default repository
$ bb repo set-default --view

# Unset the current default repository
$ bb repo set-default --unset

```

### Options

```
  -u, --unset   Unset the current default repository
  -v, --view    View the current default repository
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb repo](bb_repo.md)	 - Manage repositories

