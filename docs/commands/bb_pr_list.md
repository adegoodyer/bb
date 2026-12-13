## bb pr list

List pull requests in a repository

### Synopsis

List pull requests in a Bitbucket repository, newest first.

The search query (`--search`) matches the title and description.


```
bb pr list [flags]
```

### Aliases

```
bb pr ls
```

### Examples

```
# List open pull requests you authored
$ bb pr list --author "@me"

# List merged pull requests into main
$ bb pr list --state merged --base main

# Find a pull request by title or description
$ bb pr list --search "flaky test"

```

### Options

```
  -A, --author string     Filter by author: "@me", nickname, display name or {uuid}
  -B, --base string       Filter by base (destination) branch
  -d, --draft             Filter by draft state
  -H, --head string       Filter by head (source) branch
  -q, --jq expression     Filter JSON output using a jq expression
      --json fields       Output JSON with the specified fields
  -L, --limit int         Maximum number of items to fetch (default 30)
  -S, --search string     Search title and description
  -s, --state string      Filter by state: {open|closed|merged|all} (default "open")
  -t, --template string   Format JSON output using a Go template; see "bb help formatting"
  -w, --web               List pull requests in the web browser
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb pr](bb_pr.md)	 - Manage pull requests

