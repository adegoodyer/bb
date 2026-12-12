## bb ssh-key add

Add an SSH key to your Bitbucket account

### Synopsis

Add an SSH public key to your Bitbucket account.

The key is read from the file, or standard input when the file is "-" or omitted.
The title defaults to the key's comment.


```
bb ssh-key add [<key-file>] [flags]
```

### Examples

```
$ bb ssh-key add ~/.ssh/id_ed25519.pub
$ bb ssh-key add ~/.ssh/id_ed25519.pub --title "Work laptop"

```

### Options

```
  -t, --title string   Title for the new key
      --type string    Type of the ssh key: only {authentication} is supported
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb ssh-key](bb_ssh-key.md)	 - Manage SSH keys

