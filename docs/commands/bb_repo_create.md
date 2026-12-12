## bb repo create

Create a new repository

### Synopsis

Create a new Bitbucket repository.

To create a repository interactively, use `bb repo create` with no arguments.

To create a remote repository non-interactively, supply the repository name and one of
`--public` or `--private`. Without a workspace, the default workspace is used.
Without `--project`, Bitbucket puts the repository in the workspace's default project.

To push an existing local repository, use `--source` with the path to it, and
`--push` to push the current branch.


```
bb repo create [<[workspace/]name>] [flags]
```

### Examples

```
# Create a repository interactively
$ bb repo create

# Create a private repository in a project
$ bb repo create acme/widgets --private --project WID

# Create a repository from the current directory and push it
$ bb repo create widgets --private --source . --push

```

### Options

```
  -c, --clone                Clone the new repository to the current directory
  -d, --description string   Description of the repository
      --disable-issues       Disable issues in the new repository
      --disable-wiki         Disable wiki in the new repository
      --fork-policy string   Fork policy: {allow_forks|no_public_forks|no_forks}
  -h, --homepage URL         Repository home page URL
      --internal             Not supported by Bitbucket
      --language string      Primary language of the repository
      --private              Make the new repository private
      --project key          Bitbucket project key for the new repository
      --public               Make the new repository public
      --push                 Push local commits to the new repository
  -r, --remote string        Specify remote name for the new repository (default "origin")
  -s, --source path          Specify path to local repository to use as source
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb repo](bb_repo.md)	 - Manage repositories

