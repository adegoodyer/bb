## bb completion fish

Generate the autocompletion script for fish

### Synopsis

Generate the autocompletion script for the fish shell.

To load completions in your current shell session:

	bb completion fish | source

To load completions for every new session, execute once:

	bb completion fish > ~/.config/fish/completions/bb.fish

You will need to start a new shell for this setup to take effect.


```
bb completion fish [flags]
```

### Options

```
      --no-descriptions   disable completion descriptions
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb completion](bb_completion.md)	 - Generate shell completion scripts

