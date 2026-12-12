## bb run rerun

Rerun a run

### Synopsis

Start a new run of the same pipeline, on the same branch or commit, as an earlier run.

Bitbucket's API can't rerun only a run's failed steps.


```
bb run rerun [<run-id>] [flags]
```

### Options

```
      --failed   Not supported by Bitbucket
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb run](bb_run.md)	 - View details about pipeline runs

