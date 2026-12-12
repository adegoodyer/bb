## bb repo edit

Edit repository settings

### Synopsis

Edit repository settings.

With no argument, the current repository is edited. Without flags, in a terminal,
you are asked which settings to edit.

Editing requires the admin:repository:bitbucket scope.


```
bb repo edit [<repository>] [flags]
```

### Examples

```
$ bb repo edit --description "Makes widgets" --homepage https://widgets.example
$ bb repo edit acme/widgets --visibility private --accept-visibility-change-consequences
$ bb repo edit --enable-issues=false --fork-policy no_public_forks

```

### Options

```
      --accept-visibility-change-consequences   Accept the consequences of changing the repository visibility
      --default-branch name                     Set the default branch name for the repository
  -d, --description string                      Description of the repository
      --enable-issues                           Enable issues in the repository
      --enable-wiki                             Enable wiki in the repository
      --fork-policy string                      Fork policy: {allow_forks|no_public_forks|no_forks}
  -h, --homepage URL                            Repository home page URL
      --language string                         Primary language of the repository
      --project key                             Move the repository to the project with this key
      --visibility string                       Change the visibility of the repository to {public,private}
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb repo](bb_repo.md)	 - Manage repositories

