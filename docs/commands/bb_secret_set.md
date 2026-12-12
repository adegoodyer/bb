## bb secret set

Create or update secrets

### Synopsis

Set a value for a secret.

The value is read from `--body`, standard input, or a prompt in a terminal. With
`--env-file`, every KEY=VALUE line of a dotenv file is set.

Setting an existing plain variable as a secret secures it; its value can then no longer be read.


```
bb secret set <secret-name> [flags]
```

### Examples

```
# Paste the secret in the prompt
$ bb secret set API_KEY

# Read the secret from a file
$ bb secret set DEPLOY_KEY < key.pem

# Set a workspace-level secret
$ bb secret set NPM_TOKEN --workspace acme --body "$NPM_TOKEN"

# Set secrets for a deployment environment from a .env file
$ bb secret set --env Production --env-file .env.production

```

### Options

```
  -b, --body string        The value for the secret (reads from standard input if not specified)
  -e, --env string         Use variables of this deployment environment
  -f, --env-file file      Load secret names and values from a dotenv-formatted file
  -o, --org string         Alias of --workspace
  -w, --workspace string   Use workspace-level variables in this workspace
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb secret](bb_secret.md)	 - Manage Bitbucket Pipelines secrets

