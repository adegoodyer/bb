// Package api is `bb api`.
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/internal/git"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/iostreams"
	"github.com/cli/go-gh/v2/pkg/jq"
	"github.com/cli/go-gh/v2/pkg/jsonpretty"
	"github.com/cli/go-gh/v2/pkg/template"
	"github.com/spf13/cobra"
)

type Options struct {
	IO         *iostreams.IOStreams
	HttpClient func(workspace string) (*http.Client, error)
	BaseRepo   func() (bbrepo.Repo, error)
	GitClient  *git.Client

	Path           string
	Method         string
	MethodExplicit bool
	Fields         []field
	Paginate       bool
	Slurp          bool
	FilterOutput   string
	Template       string
	Headers        []string
	RequestInput   string
	ShowHeaders    bool
	Silent         bool
}

func NewCmdApi(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{IO: f.IOStreams, HttpClient: f.HttpClient, BaseRepo: f.BaseRepo, GitClient: f.GitClient}
	cmd := &cobra.Command{
		Use:   "api <endpoint>",
		Short: "Make an authenticated Bitbucket API request",
		Long: heredoc.Docf(`
			Makes an authenticated HTTP request to the Bitbucket Cloud API and prints the response.

			The endpoint argument is a path relative to %[1]shttps://api.bitbucket.org/2.0/%[1]s,
			or a full URL (such as a %[1]snext%[1]s link from a previous response).

			Placeholder values %[1]s{workspace}%[1]s (or %[1]s{owner}%[1]s), %[1]s{repo}%[1]s and %[1]s{branch}%[1]s in the
			endpoint argument are replaced with values from the repository of the current directory
			(or BB_REPO) and its checked-out branch.

			The default HTTP request method is "GET" normally and "POST" if any parameters
			were added. Override the method with %[1]s--method%[1]s.

			Pass one or more %[1]s-f/--raw-field%[1]s values in "key=value" format to add static string
			parameters to the request payload. To add non-string values, see %[1]s-F/--field%[1]s below.
			Note that adding request parameters will automatically switch the request method to "POST".
			To send the parameters as a "GET" query string instead, use %[1]s--method GET%[1]s.

			The %[1]s-F/--field%[1]s flag has magic type conversion based on the format of the value:

			- literal values "true", "false", "null", and integer numbers get converted to
			  appropriate JSON types;
			- if the value starts with "@", the rest of the value is interpreted as a
			  filename to read the value from. Pass "-" to read from standard input.

			For nested parameters, use bracket syntax: %[1]skey[subkey]=value%[1]s. For arrays,
			use %[1]skey[]=value1%[1]s, %[1]skey[]=value2%[1]s; for an array of objects, use
			%[1]skey[][subkey]=value%[1]s.

			To pass a pre-constructed JSON payload, use %[1]s--input%[1]s; any fields are then sent
			as query parameters.

			With %[1]s--paginate%[1]s, bb follows each page's %[1]snext%[1]s link and prints the
			%[1]svalues%[1]s of every page joined into one JSON array. Add %[1]s--slurp%[1]s to get
			an array of the raw pages instead.
		`, "`"),
		Example: heredoc.Doc(`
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
		`),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.Path = args[0]
			opts.MethodExplicit = cmd.Flags().Changed("method")

			if opts.Paginate && opts.MethodExplicit && !strings.EqualFold(opts.Method, http.MethodGet) {
				return cmdutil.FlagErrorf("the `--paginate` option is not supported for non-GET requests")
			}
			if opts.Slurp && !opts.Paginate {
				return cmdutil.FlagErrorf("`--slurp` requires `--paginate`")
			}
			if opts.Slurp && (opts.FilterOutput != "" || opts.Template != "") {
				return cmdutil.FlagErrorf("the `--slurp` option is not supported with `--jq` or `--template`")
			}
			if err := cmdutil.MutuallyExclusive("only one of `--template` or `--jq` may be used",
				opts.FilterOutput != "", opts.Template != ""); err != nil {
				return err
			}
			if runF != nil {
				return runF(opts)
			}
			return apiRun(cmd.Context(), opts)
		},
	}
	cmd.Flags().StringVarP(&opts.Method, "method", "X", "GET", "The HTTP method for the request")
	cmd.Flags().VarP(fieldList{&opts.Fields, false}, "field", "F", "Add a typed parameter in `key=value` format (use \"@<path>\" or \"@-\" to read value from file or stdin)")
	cmd.Flags().VarP(fieldList{&opts.Fields, true}, "raw-field", "f", "Add a string parameter in `key=value` format")
	cmd.Flags().BoolVar(&opts.Paginate, "paginate", false, "Make additional HTTP requests to fetch all pages of results, joining their \"values\"")
	cmd.Flags().BoolVar(&opts.Slurp, "slurp", false, "Use with \"--paginate\" to return an array of all pages")
	cmd.Flags().StringVarP(&opts.FilterOutput, "jq", "q", "", "Query to select values from the response using jq syntax")
	cmd.Flags().StringVarP(&opts.Template, "template", "t", "", "Format JSON output using a Go template; see \"bb help formatting\"")
	cmd.Flags().StringArrayVarP(&opts.Headers, "header", "H", nil, "Add a HTTP request header in `key:value` format")
	cmd.Flags().StringVar(&opts.RequestInput, "input", "", "The `file` to use as body for the HTTP request (use \"-\" to read from standard input)")
	cmd.Flags().BoolVarP(&opts.ShowHeaders, "include", "i", false, "Include HTTP response status line and headers in the output")
	cmd.Flags().BoolVar(&opts.Silent, "silent", false, "Do not print the response body")
	return cmd
}

// errHTTPStatus marks a non-2xx response whose body and message were already printed.
var errHTTPStatus = errors.New("http status")

func apiRun(ctx context.Context, opts *Options) error {
	params, err := parseFields(opts.Fields, opts.IO.In)
	if err != nil {
		return err
	}
	method := strings.ToUpper(opts.Method)
	if len(params) > 0 && !opts.MethodExplicit {
		method = http.MethodPost
	}
	path, err := fillPlaceholders(ctx, opts.Path, opts)
	if err != nil {
		return err
	}
	httpClient, err := opts.HttpClient(pathWorkspace(path))
	if err != nil {
		return err
	}
	client := bitbucket.NewClient(httpClient)
	reqURL := client.URL(path)
	var reqBody []byte
	if opts.RequestInput != "" {
		reqBody, err = readInput(opts.RequestInput, opts.IO.In)
		if err != nil {
			return err
		}
		if !opts.MethodExplicit {
			method = http.MethodPost
		}
	}
	if len(params) > 0 {
		if method == http.MethodGet || opts.RequestInput != "" {
			reqURL, err = addQuery(reqURL, params)
		} else {
			reqBody, err = jsonBody(params)
		}
		if err != nil {
			return err
		}
	}

	if !opts.Paginate {
		b, err := doRequest(ctx, opts, client, method, reqURL, reqBody)
		if err != nil {
			return silence(err)
		}
		return writeBody(opts, b)
	}

	var values []json.RawMessage
	var pages []json.RawMessage
	for next := reqURL; next != ""; {
		b, err := doRequest(ctx, opts, client, http.MethodGet, next, nil)
		if err != nil {
			return silence(err)
		}
		var page struct {
			Values []json.RawMessage `json:"values"`
			Next   string            `json:"next"`
		}
		if err := json.Unmarshal(b, &page); err != nil {
			return fmt.Errorf("--paginate: response is not a paginated JSON object: %w", err)
		}
		values = append(values, page.Values...)
		pages = append(pages, b)
		next = page.Next
	}
	out := values
	if opts.Slurp {
		out = pages
	}
	if out == nil {
		out = []json.RawMessage{}
	}
	b, err := json.Marshal(out)
	if err != nil {
		return err
	}
	return writeBody(opts, b)
}

func readInput(path string, stdin io.Reader) ([]byte, error) {
	if path == "-" {
		return io.ReadAll(stdin)
	}
	return os.ReadFile(path)
}

// writeBody applies --jq or --template, else pretty-prints JSON when colour is on, as gh does.
func writeBody(opts *Options, b []byte) error {
	if opts.Silent {
		return nil
	}
	out := opts.IO.Out
	color := opts.IO.ColorEnabled()
	switch {
	case opts.FilterOutput != "":
		return jq.EvaluateFormatted(bytes.NewReader(b), out, opts.FilterOutput, "  ", color)
	case opts.Template != "":
		t := template.New(out, opts.IO.TerminalWidth(), color)
		if err := t.Parse(opts.Template); err != nil {
			return err
		}
		if err := t.Execute(bytes.NewReader(b)); err != nil {
			return err
		}
		return t.Flush()
	case color && json.Valid(b):
		return jsonpretty.Format(out, bytes.NewReader(b), "  ", true)
	}
	_, err := out.Write(b)
	return err
}

func silence(err error) error {
	if errors.Is(err, errHTTPStatus) {
		return cmdutil.ErrSilent
	}
	return err
}

// doRequest returns the body of a 2xx response. For any other status it prints
// the body and gh's "bb: <message> (HTTP n)" line and returns errHTTPStatus.
func doRequest(ctx context.Context, opts *Options, client *bitbucket.Client, method, reqURL string, body []byte) ([]byte, error) {
	var r io.Reader
	if body != nil {
		r = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, reqURL, r)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
	}
	for _, h := range opts.Headers {
		k, v, ok := strings.Cut(h, ":")
		if !ok {
			return nil, fmt.Errorf("header %q requires a value separated by ':'", h)
		}
		req.Header.Set(strings.TrimSpace(k), strings.TrimSpace(v))
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	if opts.ShowHeaders {
		printHeaders(opts.IO.Out, res)
	}
	if res.StatusCode >= 300 {
		_, _ = opts.IO.Out.Write(b)
		fmt.Fprintf(opts.IO.ErrOut, "bb: %s (HTTP %d)\n", errorMessage(b, res.StatusCode), res.StatusCode)
		return nil, errHTTPStatus
	}
	return b, nil
}

// errorMessage reads Bitbucket's {"error":{"message":...}} envelope.
func errorMessage(body []byte, status int) string {
	var env struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(body, &env) == nil && env.Error.Message != "" {
		return env.Error.Message
	}
	return http.StatusText(status)
}

func addQuery(rawURL string, params []paramPair) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	q := u.Query()
	for _, p := range params {
		q.Add(p.key, fmt.Sprint(p.value))
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func jsonBody(params []paramPair) ([]byte, error) {
	body, err := buildBody(params)
	if err != nil {
		return nil, err
	}
	return json.Marshal(body)
}

func printHeaders(w io.Writer, res *http.Response) {
	fmt.Fprintf(w, "%s %s\n", res.Proto, res.Status)
	names := make([]string, 0, len(res.Header))
	for k := range res.Header {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		fmt.Fprintf(w, "%s: %s\n", k, strings.Join(res.Header[k], ", "))
	}
	fmt.Fprintln(w)
}
