## bb workflow run

Run a custom pipeline

### Synopsis

Start a custom pipeline (one under `pipelines: custom:` in bitbucket-pipelines.yml).

Pass pipeline variables with `-f KEY=VALUE`. In a terminal, you are asked for the
variables the pipeline declares that weren't given; otherwise their defaults are used.


```
bb workflow run <custom-pipeline> [flags]
```

### Examples

```
$ bb workflow run deploy
$ bb workflow run deploy --ref release/1.2 -f ENV=production

```

### Options

```
  -f, --field KEY=VALUE         Set a pipeline variable in KEY=VALUE format
  -F, --raw-field stringArray   Alias of --field
  -r, --ref string              The branch to run the pipeline on (default: main branch)
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb workflow](bb_workflow.md)	 - View details about the pipelines in bitbucket-pipelines.yml

