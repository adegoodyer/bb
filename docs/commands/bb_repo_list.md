## bb repo list

List repositories in a workspace

### Synopsis

List repositories in a Bitbucket workspace, most recently updated first.

With no argument, the default workspace is used (set at login, or with BB_WORKSPACE).


```
bb repo list [<workspace>] [flags]
```

### Aliases

```
bb repo ls
```

### Options

```
      --fork                Show only forks
  -q, --jq expression       Filter JSON output using a jq expression
      --json fields         Output JSON with the specified fields
  -l, --language string     Filter by primary coding language
  -L, --limit int           Maximum number of repositories to list (default 30)
      --project key         Filter by Bitbucket project key
      --source              Show only non-forks
  -t, --template string     Format JSON output using a Go template; see "bb help formatting"
      --visibility string   Filter by repository visibility: {public|private}
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb repo](bb_repo.md)	 - Manage repositories

