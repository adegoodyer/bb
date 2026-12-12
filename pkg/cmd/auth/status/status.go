// Package status is `bb auth status`.
package status

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/iostreams"
	"github.com/spf13/cobra"
)

type Options struct {
	IO         *iostreams.IOStreams
	Config     func() (*config.Config, error)
	HttpClient func() (*http.Client, error)

	ShowToken bool
}

func NewCmdStatus(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{IO: f.IOStreams, Config: f.Config, HttpClient: f.HttpClient}
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Display active account and authentication state",
		Long: heredoc.Doc(`
			Display the authentication state of bb, checking that the stored or
			environment token is valid.
		`),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if runF != nil {
				return runF(opts)
			}
			return statusRun(cmd.Context(), opts)
		},
	}
	cmd.Flags().BoolVarP(&opts.ShowToken, "show-token", "t", false, "Display the auth token")
	return cmd
}

func statusRun(ctx context.Context, opts *Options) error {
	cfg, err := opts.Config()
	if err != nil {
		return err
	}
	cs := opts.IO.ColorScheme()
	out := opts.IO.Out

	creds, err := cfg.Credentials()
	if errors.Is(err, config.ErrNotLoggedIn) {
		fmt.Fprintf(opts.IO.ErrOut, "You are not logged into Bitbucket. To log in, run: %s\n", cs.Bold("bb auth login"))
		return cmdutil.ErrSilent
	}
	if err != nil {
		return err
	}

	httpClient, err := opts.HttpClient()
	if err != nil {
		return err
	}
	account := cfg.User()
	user, apiErr := bitbucket.NewClient(httpClient).CurrentUser(ctx)
	if apiErr == nil {
		account = user.Nickname
	}

	fmt.Fprintln(out, cs.Bold(config.Host))
	if apiErr != nil {
		if account != "" {
			fmt.Fprintf(out, "  %s Failed to log in to %s account %s (%s)\n", cs.FailureIcon(), config.Host, cs.Bold(account), creds.Source)
		} else {
			fmt.Fprintf(out, "  %s Failed to log in to %s using token (%s)\n", cs.FailureIcon(), config.Host, creds.Source)
		}
		var httpErr *bitbucket.HTTPError
		if errors.As(apiErr, &httpErr) && httpErr.StatusCode == http.StatusUnauthorized && !strings.Contains(httpErr.Message, "registered email") {
			fmt.Fprintf(out, "  - The token in %s is invalid.\n", creds.Source)
		} else {
			fmt.Fprintf(out, "  - Failed to check the token: %s\n", apiErr)
		}
		if creds.Source != config.SourceEnv {
			fmt.Fprintf(out, "  - To re-authenticate, run: %s\n", cs.Bold("bb auth login"))
			fmt.Fprintf(out, "  - To forget about this account, run: %s\n", cs.Bold("bb auth logout"))
		}
		return cmdutil.ErrSilent
	}

	fmt.Fprintf(out, "  %s Logged in to %s account %s (%s)\n", cs.SuccessIcon(), config.Host, cs.Bold(account), creds.Source)
	if creds.Email != "" {
		fmt.Fprintf(out, "  - Email: %s\n", cs.Bold(creds.Email))
	}
	fmt.Fprintf(out, "  - Git operations protocol: %s\n", cs.Bold(cfg.Get("git_protocol")))
	token := creds.Token
	if !opts.ShowToken {
		token = maskToken(token)
	}
	fmt.Fprintf(out, "  - Token: %s\n", cs.Bold(token))
	return nil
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
