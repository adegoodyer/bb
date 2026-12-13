## bb ruleset list

List rulesets for a repository

### Synopsis

List the branch patterns and types that have restrictions.

A name such as "type: feature" is for the branches of that type in the repository's
branching model.

Rules inherited from the project aren't included, as Bitbucket's API leaves them out.


```
bb ruleset list [flags]
```

### Aliases

```
bb rs ls, bb ruleset ls
```

### Options

```
  -q, --jq expression     Filter JSON output using a jq expression
      --json fields       Output JSON with the specified fields
  -t, --template string   Format JSON output using a Go template; see "bb help formatting"
  -w, --web               Open the list of rulesets in the web browser
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb ruleset](bb_ruleset.md)	 - View info about repo rulesets

