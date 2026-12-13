## bb schedule create

Create a pipeline schedule

### Synopsis

Run a pipeline at set times.

A pipeline is named as in `bb workflow list` (e.g. "custom: deploy") or by its pattern
alone (e.g. "deploy"). Pipelines for tags and pull requests can't be scheduled.

`--cron` takes the usual five fields, in UTC: minute, hour, day of month, month and day
of week. Bitbucket's own format, Quartz, also works: six or seven fields, starting with
seconds.

A schedule can't set variables, so the pipeline's defaults are used. Bitbucket can't
change a schedule's times either: delete it and create another.


```
bb schedule create <pipeline> --cron <expression> [flags]
```

### Examples

```
# Run a custom pipeline at 03:00 every day
$ bb schedule create nightly --cron "0 3 * * *"

# Run it at 18:30 from Monday to Friday, on another branch
$ bb schedule create nightly --cron "30 18 * * 1-5" --ref develop

# Run the default pipeline at 09:00 on the last day of each month
$ bb schedule create default --cron "0 0 9 L * ? *"

```

### Options

```
      --cron expression   When to run, as a cron expression in UTC
      --disabled          Create the schedule without turning it on
  -r, --ref string        The branch to run the pipeline on (default: main branch)
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb schedule](bb_schedule.md)	 - Manage pipeline schedules

