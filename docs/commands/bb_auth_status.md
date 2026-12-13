## bb auth status

Display active account and authentication state

### Synopsis

Display the authentication state of each account bb knows about, checking that its
token is valid. The active account comes first.

This also refreshes the list of workspaces each account belongs to, which decides
the account a command uses. Run it after joining a workspace.

If any account has a problem, the command exits with 1.

To change the active account, see `bb auth switch`.


```
bb auth status [flags]
```

### Options

```
  -a, --active       Display the active account only
  -t, --show-token   Display the auth token
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb auth](bb_auth.md)	 - Authenticate bb with Bitbucket

