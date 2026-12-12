## bb run watch

Watch a run until it completes, showing its progress

### Synopsis

Watch a run until it completes, showing its steps' progress.

With `--exit-status`, exit with a non-zero status if the run fails.


```
bb run watch [<run-id>] [flags]
```

### Examples

```
# Watch a run until it's done
$ bb run watch 42

# Run some other command when the run is finished
$ bb run watch 42 && notify-send 'run is done!'

```

### Options

```
      --exit-status    Exit with non-zero status if run fails
  -i, --interval int   Refresh interval in seconds (default 3)
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb run](bb_run.md)	 - View details about pipeline runs

