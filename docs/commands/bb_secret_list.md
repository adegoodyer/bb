## bb secret list

List secrets

```
bb secret list [flags]
```

### Aliases

```
bb secret ls
```

### Options

```
  -e, --env string         Use variables of this deployment environment
  -q, --jq expression      Filter JSON output using a jq expression
      --json fields        Output JSON with the specified fields
  -o, --org string         Alias of --workspace
  -t, --template string    Format JSON output using a Go template; see "bb help formatting"
  -w, --workspace string   Use workspace-level variables in this workspace
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb secret](bb_secret.md)	 - Manage Bitbucket Pipelines secrets

