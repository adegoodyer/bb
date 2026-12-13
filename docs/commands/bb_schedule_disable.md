## bb schedule disable

Disable a pipeline schedule

### Synopsis

Turn a pipeline schedule off without deleting it.

Give the schedule's ID, or the start of it, as shown by `bb schedule list`. Without one,
you are asked to pick a schedule.

```
bb schedule disable [<id>] [flags]
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb schedule](bb_schedule.md)	 - Manage pipeline schedules

