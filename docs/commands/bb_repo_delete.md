## bb repo delete

Delete a repository

### Synopsis

Delete a Bitbucket repository.

With no argument, deletes the current repository. Otherwise, deletes the specified repository.

Deletion requires authorization with the delete:repository:bitbucket scope.


```
bb repo delete [<repository>] [flags]
```

### Options

```
      --yes   Confirm deletion without prompting
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb repo](bb_repo.md)	 - Manage repositories

