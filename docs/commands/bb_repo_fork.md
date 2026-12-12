## bb repo fork

Create a fork of a repository

### Synopsis

Create a fork of a repository.

With no argument, creates a fork of the current repository. Otherwise, forks
the specified repository.

By default, the new fork is created in your default workspace; use `--workspace`
to choose another.

Inside a clone, `--remote` renames the existing `origin` remote to `upstream` and
adds the fork as `origin`. Use `--remote-name` to add it under another name instead.


```
bb repo fork [<repository>] [-- <gitflags>...] [flags]
```

### Options

```
      --clone                Clone the fork
      --fork-name string     Rename the forked repository
      --org string           Alias of --workspace
      --remote               Add a git remote for the fork
      --remote-name string   Specify the name for the new remote (default "origin")
      --workspace string     Create the fork in a workspace
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb repo](bb_repo.md)	 - Manage repositories

