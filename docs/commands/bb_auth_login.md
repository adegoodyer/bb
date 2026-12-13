## bb auth login

Log in to Bitbucket

### Synopsis

Authenticate with Bitbucket Cloud using an Atlassian API token.

The default mode is interactive: you are asked for your Atlassian account
email and an API token. Create one at https://id.atlassian.com/manage-profile/security/api-tokens
using "Create API token with scopes" and the Bitbucket app.
The minimum required scopes are 'read:user:bitbucket', 'read:workspace:bitbucket'.

Alternatively, use `--with-token` to pass in a token on standard input,
with `--email` for the account it belongs to.

The token is stored in the system credential store when available,
otherwise in plain text in the bb config directory.

Log in again with another email to add an account. bb uses the account that belongs
to the workspace a command acts on. If several or none do, it uses the active one:
the one you logged in to last, or chose with `bb auth switch`. Logging in with the
same email replaces that account's token.

To use a token for a single command, or a repository, project or workspace
access token, set BB_TOKEN (and BB_EMAIL for an API token) instead.


```
bb auth login [flags]
```

### Examples

```
# Start interactive setup
$ bb auth login

# Authenticate with a token read from a file
$ bb auth login --email me@example.com --with-token < mytoken.txt

```

### Options

```
      --email email           Atlassian account email the API token belongs to
  -p, --git-protocol string   The protocol to use for git operations: {ssh|https}
      --insecure-storage      Save authentication credentials in plain text instead of credential store
      --with-token            Read token from standard input
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb auth](bb_auth.md)	 - Authenticate bb with Bitbucket

