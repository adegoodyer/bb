## bb downloads list

List files in a repository's Downloads

```
bb downloads list [flags]
```

### Aliases

```
bb download ls, bb downloads ls
```

### Options

```
  -q, --jq expression     Filter JSON output using a jq expression
      --json fields       Output JSON with the specified fields
  -L, --limit int         Maximum number of files to list (default 30)
  -t, --template string   Format JSON output using a Go template; see "bb help formatting"
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb downloads](bb_downloads.md)	 - Manage files in a repository's Downloads

