## bb ruleset view

View information about a ruleset

### Synopsis

View the restrictions on a branch pattern or type.

Give its name as `bb ruleset list` shows it, such as "main", "release/*" or
"type: feature". Without one, you are asked to pick from the list. To see everything
that applies to a branch, use `bb ruleset check`.


```
bb ruleset view [<name>] [flags]
```

### Options

```
  -w, --web   Open the repository's branch restrictions in the browser
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb ruleset](bb_ruleset.md)	 - View info about repo rulesets

