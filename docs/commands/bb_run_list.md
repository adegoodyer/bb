## bb run list

List recent pipeline runs

### Synopsis

List recent Bitbucket Pipelines runs, newest first.

The PIPELINE column is the pipeline definition that ran, e.g. "default",
"branches: main" or "custom: deploy".

`--created` takes a date, a comparison or a range. Dates are whole days in UTC; for
part of a day, give times such as 2026-12-01T10:00:00Z. Quote comparisons, as < and >
mean something to the shell.


```
bb run list [flags]
```

### Aliases

```
bb pipeline ls, bb pipelines ls, bb run ls
```

### Examples

```
# List runs of the main branch that failed
$ bb run list --branch main --status failure

# List runs created on one day
$ bb run list --created 2026-12-01

# List runs created since a date
$ bb run list --created ">=2026-12-01"

# List runs created between two dates, including both
$ bb run list --created 2026-12-01..2026-12-13

```

### Options

```
  -b, --branch string     Filter runs by branch
  -c, --commit SHA        Filter runs by the SHA of the commit
      --created date      Filter runs by the date they were created
  -e, --event string      Filter runs by trigger: {push|manual|scheduled}
  -q, --jq expression     Filter JSON output using a jq expression
      --json fields       Output JSON with the specified fields
  -L, --limit int         Maximum number of runs to fetch (default 20)
  -s, --status string     Filter runs by status: {queued|in_progress|completed|success|failure|cancelled}
  -t, --template string   Format JSON output using a Go template; see "bb help formatting"
  -u, --user string       Filter runs by the user who triggered them ("@me", nickname, display name or {uuid})
  -w, --workflow string   Filter runs by pipeline name (e.g. a custom pipeline or branch pattern)
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb run](bb_run.md)	 - View details about pipeline runs

