## bb schedule

Manage pipeline schedules

### Synopsis

Run pipelines at set times.

Schedules are kept by Bitbucket, not in bitbucket-pipelines.yml. To see the runs they
started, use `bb run list --event schedule`.


### Options

```
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb](bb.md)	 - Bitbucket CLI
* [bb schedule create](bb_schedule_create.md)	 - Create a pipeline schedule
* [bb schedule delete](bb_schedule_delete.md)	 - Delete a pipeline schedule
* [bb schedule disable](bb_schedule_disable.md)	 - Disable a pipeline schedule
* [bb schedule enable](bb_schedule_enable.md)	 - Enable a pipeline schedule
* [bb schedule list](bb_schedule_list.md)	 - List pipeline schedules

