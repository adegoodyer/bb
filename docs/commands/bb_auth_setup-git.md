## bb auth setup-git

Setup git with bb

### Synopsis

Configure git to use bb as the credential helper for bitbucket.org, so git over
HTTPS uses the token bb is logged in with.

With several accounts, git uses the one that belongs to the repository's workspace.

This replaces any other credential helper configured for https://bitbucket.org
in your global git config.


```
bb auth setup-git [flags]
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb auth](bb_auth.md)	 - Authenticate bb with Bitbucket

