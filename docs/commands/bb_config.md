## bb config

Manage configuration for bb

### Synopsis

Display or change configuration settings for bb.

Current respected settings:
- `git_protocol`: the protocol to use for git clone and push operations {https|ssh} (default https)
- `editor`: the text editor program to use for authoring text
- `prompt`: toggle interactive prompting in the terminal {enabled|disabled} (default enabled)
- `pager`: the terminal pager program to send standard output to
- `browser`: the web browser to use for opening URLs
- `default_workspace`: the workspace used when a repository or workspace is not otherwise specified, kept for each account


### Examples

```
$ bb config set git_protocol ssh
$ bb config get default_workspace
$ bb config list

```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb](bb.md)	 - Bitbucket CLI
* [bb config get](bb_config_get.md)	 - Print the value of a given configuration key
* [bb config list](bb_config_list.md)	 - Print a list of configuration keys and values
* [bb config set](bb_config_set.md)	 - Update configuration with a value for the given key

