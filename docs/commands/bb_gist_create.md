## bb gist create

Create a new snippet

### Synopsis

Create a new Bitbucket snippet with the given files.

Snippets are private (secret) unless `--public` is given. With no files, or "-", the
content is read from standard input; name it with `--filename`.


```
bb gist create [<filename>... | -] [flags]
```

### Aliases

```
bb gist new, bb snippet new, bb snippets new
```

### Examples

```
# Create a snippet from a file
$ bb gist create deploy.sh

# Create a public snippet with a title
$ bb gist create --public -d "Handy aliases" aliases.sh

# Create a snippet from standard input
$ kubectl get pods | bb gist create --filename pods.txt

```

### Options

```
  -d, --desc string        A title for this snippet
  -f, --filename string    Provide a filename to be used when reading from standard input
  -p, --public             Make the snippet public (default: private)
  -w, --web                Open the web browser with the created snippet
      --workspace string   Workspace to create the snippet in (default: your default workspace)
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb gist](bb_gist.md)	 - Manage snippets

