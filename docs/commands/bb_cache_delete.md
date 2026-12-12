## bb cache delete

Delete Bitbucket Pipelines caches

### Synopsis

Delete Bitbucket Pipelines caches.

Deleting by key removes every version of that cache; deleting by ID removes one.


```
bb cache delete [<cache-id> | <cache-key> | --all] [flags]
```

### Examples

```
# Delete every version of a cache by key
$ bb cache delete go-mod

# Delete a cache by ID
$ bb cache delete 3c8b5f0e-2b7f-4a8e-9c2d-1a2b3c4d5e6f

# Delete all caches
$ bb cache delete --all

```

### Options

```
  -a, --all                          Delete all caches
      --succeed-on-no-caches --all   Return exit code 0 if no caches found. Must be used in conjunction with --all
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb cache](bb_cache.md)	 - Manage Bitbucket Pipelines caches

