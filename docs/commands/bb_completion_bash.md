## bb completion bash

Generate the autocompletion script for bash

### Synopsis

Generate the autocompletion script for the bash shell.

This script depends on the 'bash-completion' package.
If it is not installed already, you can install it via your OS's package manager.

To load completions in your current shell session:

	source <(bb completion bash)

To load completions for every new session, execute once:

#### Linux:

	bb completion bash > /etc/bash_completion.d/bb

#### macOS:

	bb completion bash > $(brew --prefix)/etc/bash_completion.d/bb

You will need to start a new shell for this setup to take effect.


```
bb completion bash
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

