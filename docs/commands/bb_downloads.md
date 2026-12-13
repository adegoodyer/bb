## bb downloads

Manage files in a repository's Downloads

### Synopsis

Manage the files in a repository's Downloads, such as release builds.

Downloads are a flat list of files: Bitbucket has no releases, tags or notes for them.
Listing and getting files needs read:repository:bitbucket; uploading and deleting
need write:repository:bitbucket.


### Aliases

```
bb download
```

### Examples

```
$ bb downloads upload dist/*.tar.gz
$ bb downloads list
$ bb downloads get -p "*linux*"

```

### Options

```
  -R, --repo [WORKSPACE/]REPO   Select another repository using the [WORKSPACE/]REPO format
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb](bb.md)	 - Bitbucket CLI
* [bb downloads delete](bb_downloads_delete.md)	 - Delete files from a repository's Downloads
* [bb downloads get](bb_downloads_get.md)	 - Download files from a repository's Downloads
* [bb downloads list](bb_downloads_list.md)	 - List files in a repository's Downloads
* [bb downloads upload](bb_downloads_upload.md)	 - Upload files to a repository's Downloads

