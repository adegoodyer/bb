## bb repo deploy-key

Manage deploy keys in a repository

### Synopsis

Manage a repository's deploy keys: read-only SSH keys for automation.

Managing deploy keys, including listing them, requires the
admin:repository:bitbucket scope; adding one also needs write:ssh-key:bitbucket.


### Options

```
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb repo](bb_repo.md)	 - Manage repositories
* [bb repo deploy-key add](bb_repo_deploy-key_add.md)	 - Add a deploy key to a repository
* [bb repo deploy-key delete](bb_repo_deploy-key_delete.md)	 - Delete a deploy key from a repository
* [bb repo deploy-key list](bb_repo_deploy-key_list.md)	 - List deploy keys in a repository

