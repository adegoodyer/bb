## bb schedule list

List pipeline schedules

### Synopsis

List a repository's pipeline schedules.

Times are in UTC. A schedule that ordinary cron can't express, such as the last day of
the month, is shown as Bitbucket's own Quartz expression.


```
bb schedule list [flags]
```

### Aliases

```
bb schedule ls
```

### Options

```
  -q, --jq expression     Filter JSON output using a jq expression
      --json fields       Output JSON with the specified fields
  -t, --template string   Format JSON output using a Go template; see "bb help formatting"
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb schedule](bb_schedule.md)	 - Manage pipeline schedules

