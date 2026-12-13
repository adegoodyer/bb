## bb ruleset

View info about repo rulesets

### Synopsis

View a repository's branch restrictions: who can push or merge, and what a pull
request needs first. Bitbucket keeps a set of them for each branch pattern or type.

Rules inherited from the project aren't included, as Bitbucket's API leaves them out.
Viewing any needs admin access to the repository.


### Aliases

```
bb rs
```

### Examples

```
$ bb ruleset list
$ bb ruleset view main
$ bb ruleset check my-branch

```

### Options

```
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb](bb.md)	 - Bitbucket CLI
* [bb ruleset check](bb_ruleset_check.md)	 - View rules that would apply to a given branch
* [bb ruleset list](bb_ruleset_list.md)	 - List rulesets for a repository
* [bb ruleset view](bb_ruleset_view.md)	 - View information about a ruleset

