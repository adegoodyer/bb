## bb completion zsh

Generate the autocompletion script for zsh

### Synopsis

Generate the autocompletion script for the zsh shell.

If shell completion is not already enabled in your environment you will need
to enable it.  You can execute the following once:

	echo "autoload -U compinit; compinit" >> ~/.zshrc

To load completions in your current shell session:

	source <(bb completion zsh)

To load completions for every new session, execute once:

#### Linux:

	bb completion zsh > "${fpath[1]}/_bb"

#### macOS:

	bb completion zsh > $(brew --prefix)/share/zsh/site-functions/_bb

You will need to start a new shell for this setup to take effect.


```
bb completion zsh [flags]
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

