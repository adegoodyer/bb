## bb workflow view

View the summary of a pipeline

### Synopsis

View a pipeline's steps and recent runs.

A pipeline is named as in `bb workflow list` (e.g. "custom: deploy") or by its
pattern alone (e.g. "deploy").


```
bb workflow view <pipeline> [flags]
```

### Options

```
  -r, --ref string   The branch or tag to read bitbucket-pipelines.yml from
  -w, --web          Open bitbucket-pipelines.yml in the browser
  -y, --yaml         View the pipeline's YAML
```

### Options inherited from parent commands

```
      --help                    Show help for command
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### SEE ALSO

* [bb workflow](bb_workflow.md)	 - View details about the pipelines in bitbucket-pipelines.yml

