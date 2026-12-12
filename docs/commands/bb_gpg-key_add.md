## bb gpg-key add

Add a GPG key to your Bitbucket account

### Synopsis

Add an ASCII-armored GPG public key, read from the file or from standard input when the file is "-" or omitted.

Bitbucket only accepts a key that includes an email address on your account.

```
bb gpg-key add [<key-file>] [flags]
```

### Examples

```
$ gpg --armor --export mona@example.com | bb gpg-key add
$ bb gpg-key add key.asc
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb gpg-key](bb_gpg-key.md)	 - Manage GPG keys

