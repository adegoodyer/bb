## bb cache list

List Bitbucket Pipelines caches

```
bb cache list [flags]
```

### Aliases

```
bb cache ls
```

### Options

```
  -q, --jq expression     Filter JSON output using a jq expression
      --json fields       Output JSON with the specified fields
  -k, --key string        Filter by cache key prefix
  -L, --limit int         Maximum number of caches to fetch (default 30)
  -O, --order string      Order of caches returned: {asc|desc} (default "desc")
  -S, --sort string       Sort fetched caches: {created_at|size_in_bytes} (default "created_at")
  -t, --template string   Format JSON output using a Go template; see "bb help formatting"
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb cache](bb_cache.md)	 - Manage Bitbucket Pipelines caches

