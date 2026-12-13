## bb auth logout

Log out of a Bitbucket account

### Synopsis

Remove the stored authentication configuration for a Bitbucket account. If it was
the active account and others are stored, bb switches to one of them.

This only removes it locally; it does not revoke the API token.
Revoke tokens at https://id.atlassian.com/manage-profile/security/api-tokens


```
bb auth logout [flags]
```

### Examples

```
# Log out, choosing the account from a list if there are several
$ bb auth logout

# Log out of a specific account
$ bb auth logout --user me@example.com

```

### Options

```
  -u, --user string   The account to log out of, by email or nickname
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb auth](bb_auth.md)	 - Authenticate bb with Bitbucket

