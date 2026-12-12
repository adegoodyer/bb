## bb browse

Open repositories, pull requests, and more in the browser

### Synopsis

Transition from the terminal to the web browser to view and interact with:

- Pull requests
- Repository content
- Repository home page
- Repository settings, wiki, Pipelines and Downloads

A path can end in ":<line>" or ":<start>-<end>" to highlight lines. Paths are
relative to the current directory inside a clone.


```
bb browse [<number> | <path> | <commit-sha>] [flags]
```

### Examples

```
# Open the home page of the current repository
$ bb browse

# Open pull request 217
$ bb browse 217

# Open main.go at line 312
$ bb browse main.go:312

# Open the repository's Pipelines
$ bb browse --actions

# Print the URL instead of opening it
$ bb browse 217 --no-browser

```

### Options

```
  -a, --actions                  Open repository Pipelines
      --blame                    Open blame view for a file
  -b, --branch string            Select another branch by passing in the branch name
  -c, --commit string[="last"]   Select another commit by passing in the commit SHA, default is the last commit
  -n, --no-browser               Print destination URL instead of opening the browser
  -p, --projects                 Open the repository's project
  -r, --releases                 Open repository Downloads
  -R, --repo [WORKSPACE/]REPO    Select another repository using the [WORKSPACE/]REPO format
  -s, --settings                 Open repository settings
  -w, --wiki                     Open repository wiki
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb](bb.md)	 - Bitbucket CLI

