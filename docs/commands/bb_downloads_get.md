## bb downloads get

Download files from a repository's Downloads

### Synopsis

Download files from a repository's Downloads.

Name files, or match them with --pattern. With neither, in a terminal,
you choose from a list.


```
bb downloads get [<name>...] [flags]
```

### Examples

```
$ bb downloads get app.zip
$ bb downloads get -p "*.tar.gz" -D dist
$ bb downloads get notes.txt -O -

```

### Options

```
      --clobber               Overwrite existing files of the same name
  -D, --dir directory         The directory to download files into (default ".")
  -O, --output file           The file to write a single download to (use "-" to write to standard output)
  -p, --pattern stringArray   Download only files that match a glob pattern
      --skip-existing         Skip downloading when files of the same name exist
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb downloads](bb_downloads.md)	 - Manage files in a repository's Downloads

