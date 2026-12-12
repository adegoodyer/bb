## bb run view

View a summary of a pipeline run

### Synopsis

View a summary of a pipeline run and its steps.

A run can be given as its build number ("42" or "#42"), its URL or its {uuid}.


```
bb run view [<run-id>] [flags]
```

### Examples

```
# Interactively select a run to view
$ bb run view

# View a specific run
$ bb run view 42

# View the full log of the failed steps
$ bb run view 42 --log-failed

# Exit non-zero if the run failed
$ bb run view 42 --exit-status && echo "run passed"

```

### Options

```
      --exit-status       Exit with non-zero status if the run failed
  -j, --job name          View a specific step by name or {uuid}
  -q, --jq expression     Filter JSON output using a jq expression
      --json fields       Output JSON with the specified fields
      --log               View full log for the run or a specific step
      --log-failed        View the log for any failed steps in the run
  -t, --template string   Format JSON output using a Go template; see "bb help formatting"
  -w, --web               Open run in the browser
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb run](bb_run.md)	 - View details about pipeline runs

