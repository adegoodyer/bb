## bb status

Print information about relevant pull requests across repositories

### Synopsis

Show your open pull requests across a workspace, and pull requests where you are a
reviewer.

Bitbucket has no workspace-wide query for review requests, so bb checks the most
recently updated repositories (20 by default; change with `--limit`).


```
bb status [flags]
```

### Examples

```
$ bb status
$ bb status --workspace acme --exclude acme/legacy

```

### Options

```
  -e, --exclude strings    Comma separated list of repos to exclude in workspace/name format
  -L, --limit int          Number of recently updated repositories to check for review requests (default 20)
  -o, --org string         Alias of --workspace
  -w, --workspace string   Report status within a workspace (default: your default workspace)
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb](bb.md)	 - Bitbucket CLI

