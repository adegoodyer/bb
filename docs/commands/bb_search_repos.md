## bb search repos

Search for repositories

### Synopsis

Search repositories in a workspace whose name or description contains the query.

```
bb search repos <query> [flags]
```

### Examples

```
$ bb search repos widget
$ bb search repos api --language go --visibility private

```

### Options

```
      --include-forks string   Include forks in fetched repositories: {false|true|only} (default "false")
  -q, --jq expression          Filter JSON output using a jq expression
      --json fields            Output JSON with the specified fields
      --language string        Filter based on the coding language
  -L, --limit int              Maximum number of repositories to fetch (default 30)
  -t, --template string        Format JSON output using a Go template; see "bb help formatting"
      --visibility string      Filter based on visibility: {public|private}
  -w, --workspace string       Workspace to search (default: your default workspace)
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb search](bb_search.md)	 - Search for repositories, pull requests, and code

