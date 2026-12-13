// Package status is `bb auth status`.
package status

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/iostreams"
	"github.com/spf13/cobra"
)

type Options struct {
	IO              *iostreams.IOStreams
	Config          func() (*config.Config, error)
	PlainHttpClient func() *http.Client

	ShowToken bool
	Active    bool
}

func NewCmdStatus(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{IO: f.IOStreams, Config: f.Config, PlainHttpClient: f.PlainHttpClient}
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Display active account and authentication state",
		Long: heredoc.Docf(`
			Display the authentication state of each account bb knows about, checking that its
			token is valid. The active account comes first.

			This also refreshes the list of workspaces each account belongs to, which decides
			the account a command uses. Run it after joining a workspace.

			If any account has a problem, the command exits with 1.

			To change the active account, see %[1]sbb auth switch%[1]s.
		`, "`"),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if runF != nil {
				return runF(opts)
			}
			return statusRun(cmd.Context(), opts)
		},
	}
	cmd.Flags().BoolVarP(&opts.ShowToken, "show-token", "t", false, "Display the auth token")
	cmd.Flags().BoolVarP(&opts.Active, "active", "a", false, "Display the active account only")
	return cmd
}

// entry is one account to report on; account is empty for BB_TOKEN.
type entry struct {
	account config.Account
	creds   config.Credentials
	credErr error
	active  bool
}

func entries(cfg *config.Config, activeOnly bool) []entry {
	var first, rest []entry
	env, err := cfg.Credentials()
	fromEnv := err == nil && env.Source == config.SourceEnv
	if fromEnv {
		first = append(first, entry{creds: env, active: true})
	}
	for _, a := range cfg.Accounts() {
		creds, err := cfg.CredentialsFor(a.ID())
		e := entry{account: a, creds: creds, credErr: err, active: a.Active && !fromEnv}
		if e.active {
			first = append(first, e)
		} else {
			rest = append(rest, e)
		}
	}
	if activeOnly {
		return first
	}
	return append(first, rest...)
}

func statusRun(ctx context.Context, opts *Options) error {
	cfg, err := opts.Config()
	if err != nil {
		return err
	}
	cs := opts.IO.ColorScheme()

	list := entries(cfg, opts.Active)
	if len(list) == 0 {
		fmt.Fprintf(opts.IO.ErrOut, "You are not logged into Bitbucket. To log in, run: %s\n", cs.Bold("bb auth login"))
		return cmdutil.ErrSilent
	}

	failed := false
	fmt.Fprintln(opts.IO.Out, cs.Bold(config.Host))
	for i, e := range list {
		if i > 0 {
			fmt.Fprintln(opts.IO.Out)
		}
		if !printEntry(ctx, opts, cfg, e) {
			failed = true
		}
	}
	if failed {
		return cmdutil.ErrSilent
	}
	return nil
}

// printEntry checks and prints one account, reporting whether its token works.
func printEntry(ctx context.Context, opts *Options, cfg *config.Config, e entry) bool {
	cs := opts.IO.ColorScheme()
	out := opts.IO.Out
	name, email, source := e.account.User, e.creds.Email, e.creds.Source

	var workspaces []string
	err := e.credErr
	if err != nil {
		email, source = e.account.Email, config.SourceKeyring
	} else {
		client := bitbucket.NewClient(&http.Client{Transport: &bitbucket.AuthTransport{
			Base: opts.PlainHttpClient().Transport, Email: e.creds.Email, Token: e.creds.Token,
		}})
		var user *bitbucket.User
		if user, err = client.CurrentUser(ctx); err == nil {
			name = user.Nickname
			workspaces = refreshWorkspaces(ctx, client, cfg, e)
		}
	}

	switch {
	case err == nil:
		fmt.Fprintf(out, "  %s Logged in to %s account %s (%s)\n", cs.SuccessIcon(), config.Host, cs.Bold(name), source)
	case name != "":
		fmt.Fprintf(out, "  %s Failed to log in to %s account %s (%s)\n", cs.FailureIcon(), config.Host, cs.Bold(name), source)
	default:
		fmt.Fprintf(out, "  %s Failed to log in to %s using token (%s)\n", cs.FailureIcon(), config.Host, source)
	}
	fmt.Fprintf(out, "  - Active account: %s\n", cs.Bold(strconv.FormatBool(e.active)))
	if email != "" {
		fmt.Fprintf(out, "  - Email: %s\n", cs.Bold(email))
	}
	if len(workspaces) > 0 {
		fmt.Fprintf(out, "  - Workspaces: %s\n", cs.Bold(strings.Join(workspaces, ", ")))
	}

	if err != nil {
		var httpErr *bitbucket.HTTPError
		switch {
		case e.credErr != nil:
			fmt.Fprintf(out, "  - No token found in the %s.\n", source)
		case errors.As(err, &httpErr) && httpErr.StatusCode == http.StatusUnauthorized && !strings.Contains(httpErr.Message, "registered email"):
			fmt.Fprintf(out, "  - The token in %s is invalid.\n", source)
		default:
			fmt.Fprintf(out, "  - Failed to check the token: %s\n", err)
		}
		if source != config.SourceEnv {
			fmt.Fprintf(out, "  - To re-authenticate, run: %s\n", cs.Bold("bb auth login"))
			fmt.Fprintf(out, "  - To forget about this account, run: %s\n", cs.Bold("bb auth logout -u "+e.account.ID()))
		}
		return false
	}

	fmt.Fprintf(out, "  - Git operations protocol: %s\n", cs.Bold(cfg.Get("git_protocol")))
	token := e.creds.Token
	if !opts.ShowToken {
		token = maskToken(token)
	}
	fmt.Fprintf(out, "  - Token: %s\n", cs.Bold(token))
	return true
}

// refreshWorkspaces fetches the account's workspaces and stores them, unless it's
// BB_TOKEN. Failing to is not a problem with the token, so it's ignored.
func refreshWorkspaces(ctx context.Context, client *bitbucket.Client, cfg *config.Config, e entry) []string {
	all, err := client.UserWorkspaces(ctx)
	if err != nil {
		return nil
	}
	slugs := make([]string, len(all))
	for i, w := range all {
		slugs[i] = w.Slug
	}
	if e.creds.Source != config.SourceEnv {
		_ = cfg.SaveWorkspaces(e.account.ID(), slugs)
	}
	return slugs
}

// maskToken keeps the 5-character Atlassian type prefix (e.g. ATATT, ATCTT) and
// uses a fixed-width mask: Atlassian tokens are ~190 characters, unlike gh's 40.
func maskToken(t string) string {
	const mask = "************"
	if len(t) <= 5 {
		return mask
	}
	return t[:5] + mask
}
