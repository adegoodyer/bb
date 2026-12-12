## bb completion

Generate shell completion scripts

### Synopsis

Generate shell completion scripts for bb commands.

When installing bb through a package manager, it's possible that no additional
shell configuration is necessary to gain completion support.

Without --shell, the shell is taken from $SHELL.

### bash

Add this to your ~/.bashrc:

    eval "$(bb completion -s bash)"

### zsh

Generate a _bb completion script and put it somewhere in your $fpath:

    bb completion -s zsh > /usr/local/share/zsh/site-functions/_bb

### fish

    bb completion -s fish > ~/.config/fish/completions/bb.fish

### PowerShell

Add this to your profile:

    Invoke-Expression -Command $(bb completion -s powershell | Out-String)


```
bb completion -s <shell> [flags]
```

### Options

```
  -s, --shell string   Shell type: {bash|zsh|fish|powershell}
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb](bb.md)	 - Bitbucket CLI

