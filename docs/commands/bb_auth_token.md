## bb auth token

Print the authentication token bb uses

### Synopsis

Print the API token bb uses for Bitbucket: BB_TOKEN if set, otherwise the active
account's stored token.

With `--user`, print that account's stored token instead.


```
bb auth token [flags]
```

### Examples

```
# Run one command as another account, without switching
$ BB_EMAIL=me@example.com BB_TOKEN=$(bb auth token --user me@example.com) bb pr list

```

### Options

```
  -u, --user string   The account to output the token for, by email or nickname
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb auth](bb_auth.md)	 - Authenticate bb with Bitbucket

