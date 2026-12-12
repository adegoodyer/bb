## bb repo view

View a repository

### Synopsis

Display the description and the README of a Bitbucket repository.

With no argument, the repository for the current directory is displayed.

With `--web`, open the repository in a web browser instead.

With `--branch`, view a specific branch of the repository.


```
bb repo view [<repository>] [flags]
```

### Options

```
  -b, --branch string     View a specific branch of the repository
  -q, --jq expression     Filter JSON output using a jq expression
      --json fields       Output JSON with the specified fields
  -t, --template string   Format JSON output using a Go template; see "bb help formatting"
  -w, --web               Open a repository in the browser
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb repo](bb_repo.md)	 - Manage repositories

