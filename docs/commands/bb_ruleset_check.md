## bb ruleset check

View rules that would apply to a given branch

### Synopsis

View the rules that apply to a branch, from every pattern and type that matches it.

The branch doesn't need to exist. Without one, the current branch is used;
`--default` is for the repository's main branch.

Rules inherited from the project aren't included, as Bitbucket's API leaves them out.


```
bb ruleset check [<branch>] [flags]
```

### Examples

```
# View all rules that apply to the current branch
$ bb ruleset check

# View all rules that apply to a branch named "my-branch" in a different repository
$ bb ruleset check my-branch --repo workspace/repo

# View all rules that apply to the main branch
$ bb ruleset check --default

```

### Options

```
      --default   Check rules on default branch
  -w, --web       Open the repository's branch restrictions in the browser
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb ruleset](bb_ruleset.md)	 - View info about repo rulesets

