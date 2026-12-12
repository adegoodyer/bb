## bb variable set

Create or update variables

### Synopsis

Set a value for a variable.

The value is read from `--body`, standard input, or a prompt in a terminal. With
`--env-file`, every KEY=VALUE line of a dotenv file is set.


```
bb variable set <variable-name> [flags]
```

### Examples

```
$ bb variable set REGION --body eu-west-1
$ bb variable set CONFIG < config.json
$ bb variable set --env Production --env-file .env.production

```

### Options

```
  -b, --body string        The value for the variable (reads from standard input if not specified)
  -e, --env string         Use variables of this deployment environment
  -f, --env-file file      Load variable names and values from a dotenv-formatted file
  -o, --org string         Alias of --workspace
  -w, --workspace string   Use workspace-level variables in this workspace
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb variable](bb_variable.md)	 - Manage Bitbucket Pipelines variables

