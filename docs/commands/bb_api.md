## bb api

Make an authenticated Bitbucket API request

### Synopsis

Makes an authenticated HTTP request to the Bitbucket Cloud API and prints the response.

The endpoint argument is a path relative to `https://api.bitbucket.org/2.0/`,
or a full URL (such as a `next` link from a previous response).

Placeholder values `{workspace}` (or `{owner}`), `{repo}` and `{branch}` in the
endpoint argument are replaced with values from the repository of the current directory
(or BB_REPO) and its checked-out branch.

The default HTTP request method is "GET" normally and "POST" if any parameters
were added. Override the method with `--method`.

Pass one or more `-f/--raw-field` values in "key=value" format to add static string
parameters to the request payload. To add non-string values, see `-F/--field` below.
Note that adding request parameters will automatically switch the request method to "POST".
To send the parameters as a "GET" query string instead, use `--method GET`.

The `-F/--field` flag has magic type conversion based on the format of the value:

- literal values "true", "false", "null", and integer numbers get converted to
  appropriate JSON types;
- if the value starts with "@", the rest of the value is interpreted as a
  filename to read the value from. Pass "-" to read from standard input.

For nested parameters, use bracket syntax: `key[subkey]=value`. For arrays,
use `key[]=value1`, `key[]=value2`; for an array of objects, use
`key[][subkey]=value`.

To pass a pre-constructed JSON payload, use `--input`; any fields are then sent
as query parameters.

With `--paginate`, bb follows each page's `next` link and prints the
`values` of every page joined into one JSON array. Add `--slurp` to get
an array of the raw pages instead.


```
bb api <endpoint> [flags]
```

### Examples

```
# Show the logged-in user
$ bb api user

# List branches of the current repository
$ bb api 'repositories/{workspace}/{repo}/refs/branches' --paginate --jq '.[].name'

# List your workspaces, all pages, slugs only
$ bb api user/workspaces --paginate --jq '.[].workspace.slug'

# List open pull requests as a query string
$ bb api -X GET repositories/acme/widgets/pullrequests -f state=OPEN

# Create a pull request with a nested JSON body
$ bb api repositories/acme/widgets/pullrequests \
    -f title='Fix the thing' -f 'source[branch][name]=fix-thing' \
    -F close_source_branch=true

# Send a JSON payload from a file
$ bb api repositories/acme/widgets/pullrequests --input pr.json

```

### Options

```
  -F, --field key=value       Add a typed parameter in key=value format (use "@<path>" or "@-" to read value from file or stdin)
  -H, --header key:value      Add a HTTP request header in key:value format
  -i, --include               Include HTTP response status line and headers in the output
      --input file            The file to use as body for the HTTP request (use "-" to read from standard input)
  -q, --jq string             Query to select values from the response using jq syntax
  -X, --method string         The HTTP method for the request (default "GET")
      --paginate              Make additional HTTP requests to fetch all pages of results, joining their "values"
  -f, --raw-field key=value   Add a string parameter in key=value format
      --silent                Do not print the response body
      --slurp                 Use with "--paginate" to return an array of all pages
  -t, --template string       Format JSON output using a Go template; see "bb help formatting"
```

### Options inherited from parent commands

```
      --help   Show help for command
```

### SEE ALSO

* [bb](bb.md)	 - Bitbucket CLI

