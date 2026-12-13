## bb schedule delete

Delete a pipeline schedule

### Synopsis

Delete a pipeline schedule. Runs it has already started aren't affected.

Give the schedule's ID, or the start of it, as shown by `bb schedule list`. Without one,
you are asked to pick a schedule.

```
bb schedule delete [<id>] [flags]
```

### Options

```
  -y, --yes   Skip the confirmation prompt
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb schedule](bb_schedule.md)	 - Manage pipeline schedules

