## bb gist edit

Edit one of your snippets

### Synopsis

Edit a snippet: add (`--add`) or remove (`--remove`) a file, change its title
(`--desc`), or edit a file in your editor.


```
bb gist edit {<id> | <url>} [<filename>] [flags]
```

### Examples

```
$ bb gist edit kypj --filename notes.md
$ bb gist edit kypj --add extra.sh
$ bb gist edit kypj --remove old.sh --desc "Cleaned up"

```

### Options

```
  -a, --add string        Add a new file to the snippet
  -d, --desc string       New title for the snippet
  -f, --filename string   Select a file to edit
  -r, --remove string     Remove a file from the snippet
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb gist](bb_gist.md)	 - Manage snippets

