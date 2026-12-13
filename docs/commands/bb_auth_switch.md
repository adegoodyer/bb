## bb auth switch

Switch active Bitbucket account

### Synopsis

Switch the active account, along with its default workspace.

bb and git use the account that belongs to the workspace they act on, whichever is
active. The active account is used when several accounts or none belong to it, and
for commands about yourself, such as `bb ssh-key`.

The change applies to every terminal. With two accounts, bb switches to the other
one. With more, choose one with `--user` or at the prompt.

For a list of accounts, run `bb auth status`. To add one, run `bb auth login`.


```
bb auth switch [flags]
```

### Examples

```
# Switch to the other account, or pick one from a list
$ bb auth switch

# Switch to a specific account
$ bb auth switch --user me@example.com

```

### Options

```
  -u, --user string   The account to switch to, by email or nickname
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb auth](bb_auth.md)	 - Authenticate bb with Bitbucket

