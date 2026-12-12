## bb variable

Manage Bitbucket Pipelines variables

### Synopsis

Variables are plain (unsecured) Bitbucket pipeline variables; for secured ones, see `bb secret`.

They can be set at repository level (default), workspace level (`--workspace`) or for a
deployment environment (`--env`).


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
* [bb variable delete](bb_variable_delete.md)	 - Delete variables
* [bb variable get](bb_variable_get.md)	 - Get a variable's value
* [bb variable list](bb_variable_list.md)	 - List variables
* [bb variable set](bb_variable_set.md)	 - Create or update variables

