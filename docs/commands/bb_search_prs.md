## bb search prs

Search for pull requests

### Synopsis

Search pull requests whose title or description contains the query.

With `--repo`, every pull request in that repository is searched. Otherwise, the pull
requests of one author (`--author`, default "@me") across the workspace are searched;
Bitbucket has no workspace-wide pull request search beyond that.


```
bb search prs <query> [flags]
```

### Examples

```
$ bb search prs "flaky test"
$ bb search prs timeout -R acme/widgets --state open
$ bb search prs migration --author "Mona Lisa" --merged

```

### Options

```
      --author string           Filter by author (default "@me" without --repo)
  -B, --base string             Filter on base branch name
      --draft                   Filter based on draft state
  -H, --head string             Filter on head branch name
  -q, --jq expression           Filter JSON output using a jq expression
      --json fields             Output JSON with the specified fields
  -L, --limit int               Maximum number of pull requests to fetch (default 30)
      --merged                  Filter based on merged state
  -R, --repo [WORKSPACE/]REPO   Search all pull requests in one repository, in [WORKSPACE/]REPO format
      --state string            Filter based on state: {open|closed|merged}
  -t, --template string         Format JSON output using a Go template; see "bb help formatting"
  -w, --workspace string        Workspace to search (default: your default workspace)
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb search](bb_search.md)	 - Search for repositories, pull requests, and code

