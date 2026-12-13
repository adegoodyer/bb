// Package login is `bb auth login`.
package login

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/iostreams"
	"github.com/spf13/cobra"
)

const tokenURL = "https://id.atlassian.com/manage-profile/security/api-tokens"

var minimumScopes = []string{"read:user:bitbucket", "read:workspace:bitbucket"}

type Options struct {
	IO              *iostreams.IOStreams
	Config          func() (*config.Config, error)
	PlainHttpClient func() *http.Client
	Prompter        cmdutil.Prompter

	Email           string
	Token           string
	WithToken       bool
	GitProtocol     string
	InsecureStorage bool
	Interactive     bool
}

func NewCmdLogin(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{
		IO:              f.IOStreams,
		Config:          f.Config,
		PlainHttpClient: f.PlainHttpClient,
		Prompter:        f.Prompter,
	}

	cmd := &cobra.Command{
		Use:   "login",
		Short: "Log in to Bitbucket",
		Long: heredoc.Docf(`
			Authenticate with Bitbucket Cloud using an Atlassian API token.

			The default mode is interactive: you are asked for your Atlassian account
			email and an API token. Create one at %[1]s
			using "Create API token with scopes" and the Bitbucket app.
			The minimum required scopes are %[2]s.

			Alternatively, use %[3]s--with-token%[3]s to pass in a token on standard input,
			with %[3]s--email%[3]s for the account it belongs to.

			The token is stored in the system credential store when available,
			otherwise in plain text in the bb config directory.

			Log in again with another email to add an account. bb uses the account that belongs
			to the workspace a command acts on. If several or none do, it uses the active one:
			the one you logged in to last, or chose with %[3]sbb auth switch%[3]s. Logging in with the
			same email replaces that account's token.

			To use a token for a single command, or a repository, project or workspace
			access token, set BB_TOKEN (and BB_EMAIL for an API token) instead.
		`, tokenURL, quoteList(minimumScopes), "`"),
		Example: heredoc.Doc(`
			# Start interactive setup
			$ bb auth login

			# Authenticate with a token read from a file
			$ bb auth login --email me@example.com --with-token < mytoken.txt
		`),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if opts.WithToken {
				if opts.Email == "" {
					return cmdutil.FlagErrorf("--email required with --with-token")
				}
				b, err := io.ReadAll(opts.IO.In)
				if err != nil {
					return fmt.Errorf("failed to read token from standard input: %w", err)
				}
				opts.Token = strings.TrimSpace(string(b))
			} else if !opts.IO.CanPrompt() {
				return cmdutil.FlagErrorf("--with-token required when not running interactively")
			} else {
				opts.Interactive = true
			}
			if runF != nil {
				return runF(opts)
			}
			return loginRun(cmd.Context(), opts)
		},
	}

	cmd.Flags().BoolVar(&opts.WithToken, "with-token", false, "Read token from standard input")
	cmd.Flags().StringVar(&opts.Email, "email", "", "Atlassian account `email` the API token belongs to")
	cmd.Flags().StringVarP(&opts.GitProtocol, "git-protocol", "p", "", "The protocol to use for git operations: {ssh|https}")
	cmd.Flags().BoolVar(&opts.InsecureStorage, "insecure-storage", false, "Save authentication credentials in plain text instead of credential store")
	_ = cmd.RegisterFlagCompletionFunc("git-protocol", cmdutil.FixedCompletion("ssh", "https"))
	return cmd
}

func loginRun(ctx context.Context, opts *Options) error {
	cfg, err := opts.Config()
	if err != nil {
		return err
	}
	cs := opts.IO.ColorScheme()
	errOut := opts.IO.ErrOut

	if opts.GitProtocol != "" && opts.GitProtocol != "https" && opts.GitProtocol != "ssh" {
		return cmdutil.FlagErrorf("invalid value for --git-protocol: %q", opts.GitProtocol)
	}

	if opts.Interactive {
		if err := promptCredentials(opts); err != nil {
			return err
		}
	}
	if opts.Token == "" {
		return errors.New("no token provided")
	}

	client := bitbucket.NewClient(&http.Client{Transport: &bitbucket.AuthTransport{
		Base: opts.PlainHttpClient().Transport, Email: opts.Email, Token: opts.Token,
	}})
	user, err := client.CurrentUser(ctx)
	if err != nil {
		var httpErr *bitbucket.HTTPError
		if errors.As(err, &httpErr) && httpErr.StatusCode == http.StatusUnauthorized {
			return fmt.Errorf("error validating token: Bitbucket rejected the email or API token\n"+
				"- the email must be the one you log in to Atlassian with\n"+
				"- the token must be created with \"Create API token with scopes\", app Bitbucket, including %s\n"+
				"- see https://github.com/adegoodyer/bb#authenticate", strings.Join(minimumScopes, " and "))
		}
		return fmt.Errorf("error validating token: %w", err)
	}

	workspaces, err := client.UserWorkspaces(ctx)
	if err != nil {
		return fmt.Errorf("error listing workspaces: %w", err)
	}
	defaultWorkspace := ""
	switch {
	case len(workspaces) == 1:
		defaultWorkspace = workspaces[0].Slug
	case len(workspaces) > 1 && opts.Interactive:
		slugs := make([]string, len(workspaces))
		for i, w := range workspaces {
			slugs[i] = w.Slug
		}
		i, err := opts.Prompter.Select("Which workspace should be the default?", slugs[0], slugs)
		if err != nil {
			return err
		}
		defaultWorkspace = slugs[i]
	}

	insecure, err := cfg.Login(user.Nickname, opts.Email, opts.Token, opts.GitProtocol, opts.InsecureStorage)
	if err != nil {
		return fmt.Errorf("failed to save credentials: %w", err)
	}
	slugs := make([]string, len(workspaces))
	for i, w := range workspaces {
		slugs[i] = w.Slug
	}
	if err := cfg.SaveWorkspaces(cmp.Or(opts.Email, user.Nickname), slugs); err != nil {
		return fmt.Errorf("failed to save the account's workspaces: %w", err)
	}
	if defaultWorkspace != "" {
		// After Login, as it belongs to the account that's now active.
		_ = cfg.Set("default_workspace", defaultWorkspace)
		if err := cfg.Write(); err != nil {
			return fmt.Errorf("failed to save the default workspace: %w", err)
		}
	}
	if opts.Interactive {
		if opts.GitProtocol != "" {
			fmt.Fprintf(errOut, "- bb config set git_protocol %s\n", opts.GitProtocol)
			fmt.Fprintf(errOut, "%s Configured git protocol\n", cs.SuccessIcon())
		}
		if defaultWorkspace != "" {
			fmt.Fprintf(errOut, "- bb config set default_workspace %s\n", defaultWorkspace)
			fmt.Fprintf(errOut, "%s Configured default workspace\n", cs.SuccessIcon())
		}
	}
	if insecure && !opts.InsecureStorage {
		fmt.Fprintf(errOut, "%s Authentication credentials saved in plain text\n", cs.WarningIcon())
	}
	if opts.IO.IsStderrTTY() {
		fmt.Fprintf(errOut, "%s Logged in as %s\n", cs.SuccessIcon(), cs.Bold(user.Nickname))
	}
	return nil
}

func promptCredentials(opts *Options) error {
	if opts.GitProtocol == "" {
		protocols := []string{"https", "ssh"}
		options := []string{"HTTPS (default)", "SSH"}
		i, err := opts.Prompter.Select("What is your preferred protocol for Git operations on this host?", options[0], options)
		if err != nil {
			return err
		}
		opts.GitProtocol = protocols[i]
	}
	fmt.Fprintf(opts.IO.ErrOut, "Tip: you can generate an API token here %s\n", tokenURL)
	fmt.Fprintln(opts.IO.ErrOut, `Use "Create API token with scopes" and choose the Bitbucket app.`)
	fmt.Fprintf(opts.IO.ErrOut, "The minimum required scopes are %s.\n", quoteList(minimumScopes))
	if opts.Email == "" {
		email, err := opts.Prompter.Input("Atlassian account email:", "")
		if err != nil {
			return err
		}
		opts.Email = strings.TrimSpace(email)
	}
	token, err := opts.Prompter.Password("Paste your API token:")
	if err != nil {
		return err
	}
	opts.Token = strings.TrimSpace(token)
	return nil
}

func quoteList(s []string) string {
	q := make([]string, len(s))
	for i, v := range s {
		q[i] = "'" + v + "'"
	}
	return strings.Join(q, ", ")
}
