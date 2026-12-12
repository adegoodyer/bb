## bb search code

Search within code

### Synopsis

Search within code in a workspace, on each repository's default branch.

The search is lexical: it finds the words in the query, not regular expressions.


```
bb search code <query> [flags]
```

### Examples

```
# Search the default workspace
$ bb search code "NewClient"

# Search Go files in one repository
$ bb search code "retry" -R acme/widgets --language go

# Search files with a given name
$ bb search code "image:" --filename bitbucket-pipelines.yml

```

### Options

```
      --extension string        Filter on file extension
      --filename string         Filter on file name or path
  -q, --jq expression           Filter JSON output using a jq expression
      --json fields             Output JSON with the specified fields
      --language string         Filter results by language
  -L, --limit int               Maximum number of code results to fetch (default 30)
  -R, --repo [WORKSPACE/]REPO   Filter on repository, in [WORKSPACE/]REPO format
  -t, --template string         Format JSON output using a Go template; see "bb help formatting"
  -w, --workspace string        Workspace to search (default: your default workspace)
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb search](bb_search.md)	 - Search for repositories, pull requests, and code

