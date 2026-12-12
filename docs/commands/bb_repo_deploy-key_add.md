## bb repo deploy-key add

Add a deploy key to a repository

### Synopsis

Add a deploy key to a repository.

The key is read from the file, or standard input when the file is "-".
The title defaults to the key's comment. Bitbucket deploy keys are read-only.


```
bb repo deploy-key add <key-file> [flags]
```

### Examples

```
# generate a key pair and add the public key
$ ssh-keygen -t ed25519 -C "ci" -f ~/.ssh/widgets_deploy
$ bb repo deploy-key add ~/.ssh/widgets_deploy.pub

```

### Options

```
  -w, --allow-write    Allow write access for the key (not supported by Bitbucket)
  -t, --title string   Title of the new key
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb repo deploy-key](bb_repo_deploy-key.md)	 - Manage deploy keys in a repository

