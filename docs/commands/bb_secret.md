## bb secret

Manage Bitbucket Pipelines secrets

### Synopsis

Secrets are secured Bitbucket pipeline variables: their values can be set but never read back.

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
* [bb secret delete](bb_secret_delete.md)	 - Delete secrets
* [bb secret list](bb_secret_list.md)	 - List secrets
* [bb secret set](bb_secret_set.md)	 - Create or update secrets

