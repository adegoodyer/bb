## bb repo clone

Clone a repository locally

### Synopsis

Clone a Bitbucket repository locally. Pass additional `git clone` flags by listing
them after `--`.

If the `WORKSPACE/` portion of the `WORKSPACE/REPO` repository argument is omitted, it
defaults to the default workspace.

When a protocol scheme is not provided in the repository argument, the `git_protocol` will be
chosen from your configuration. If the protocol scheme is provided, the repository will be
cloned using the specified protocol.

If the repository is a fork, its parent repository will be added as an additional
git remote called `upstream`. The remote name can be configured using `--upstream-remote-name`.
The `--upstream-remote-name` option supports an `@owner` value which will name
the remote after the workspace of the parent repository.

If the repository is a fork, its parent repository will be set as the default remote repository.
To skip this behavior, use `--no-upstream`.


```
bb repo clone <repository> [<directory>] [-- <gitflags>...] [flags]
```

### Examples

```
# Clone a repository from a specific workspace
$ bb repo clone acme/widgets

# Clone a repository from your default workspace
$ bb repo clone widgets

# Clone a repository with additional git clone flags
$ bb repo clone acme/widgets -- --depth=1

```

### Options

```
      --no-upstream                   Do not add an upstream remote when cloning a fork
  -u, --upstream-remote-name string   Upstream remote name when cloning a fork (default "upstream")
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb repo](bb_repo.md)	 - Manage repositories

