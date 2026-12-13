// Package gpgkey is `bb gpg-key`.
package gpgkey

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/cli/go-gh/v2/pkg/tableprinter"
	"github.com/cli/go-gh/v2/pkg/text"
	"github.com/spf13/cobra"
)

func NewCmdGPGKey(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "gpg-key <command>",
		Short: "Manage GPG keys",
		Long:  "Manage the GPG keys registered with your Bitbucket account, used to verify signed commits.",
	}
	cmd.AddCommand(newCmdList(f), newCmdAdd(f), newCmdDelete(f))
	return cmd
}

func me(ctx context.Context, f *cmdutil.Factory) (*bitbucket.Client, string, error) {
	httpClient, err := f.HttpClient("")
	if err != nil {
		return nil, "", err
	}
	c := bitbucket.NewClient(httpClient)
	u, err := c.CurrentUser(ctx)
	if err != nil {
		return nil, "", err
	}
	return c, u.UUID, nil
}

func newCmdList(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List GPG keys in your Bitbucket account",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			c, user, err := me(cmd.Context(), f)
			if err != nil {
				return err
			}
			keys, err := c.ListGPGKeys(cmd.Context(), user)
			if err != nil {
				return err
			}
			if len(keys) == 0 {
				return cmdutil.NewNoResultsError("no GPG keys present in the Bitbucket account")
			}
			ios := f.IOStreams
			isTTY := ios.IsStdoutTTY()
			cs := ios.ColorScheme()
			now := time.Now()
			stamp := func(t *time.Time) string {
				if t == nil {
					return ""
				}
				return t.UTC().Format(time.RFC3339)
			}
			tp := tableprinter.New(ios.Out, isTTY, ios.TerminalWidth())
			tp.AddHeader([]string{"NAME", "KEY ID", "ADDED", "EXPIRES", "LAST USED"})
			for _, k := range keys {
				tp.AddField(k.Name, tableprinter.WithColor(cs.Bold))
				tp.AddField(k.KeyID)
				if !isTTY {
					tp.AddField(k.AddedOn.UTC().Format(time.RFC3339))
					tp.AddField(stamp(k.ExpiresOn))
					tp.AddField(stamp(k.LastUsed))
					tp.EndRow()
					continue
				}
				tp.AddField(text.RelativeTimeAgo(now, k.AddedOn), tableprinter.WithColor(cs.Muted))
				expires := "Never"
				if k.ExpiresOn != nil {
					expires = k.ExpiresOn.UTC().Format("2006-01-02")
				}
				tp.AddField(expires)
				used := "never"
				if k.LastUsed != nil {
					used = text.RelativeTimeAgo(now, *k.LastUsed)
				}
				tp.AddField(used, tableprinter.WithColor(cs.Muted))
				tp.EndRow()
			}
			return tp.Render()
		},
	}
}

func newCmdAdd(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:     "add [<key-file>]",
		Short:   "Add a GPG key to your Bitbucket account",
		Long:    "Add an ASCII-armored GPG public key, read from the file or from standard input when the file is \"-\" or omitted.\n\nBitbucket only accepts a key that includes an email address on your account.",
		Example: "$ gpg --armor --export mona@example.com | bb gpg-key add\n$ bb gpg-key add key.asc",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var raw []byte
			var err error
			if len(args) == 0 || args[0] == "-" {
				raw, err = io.ReadAll(f.IOStreams.In)
			} else {
				raw, err = os.ReadFile(args[0])
			}
			if err != nil {
				return err
			}
			if strings.TrimSpace(string(raw)) == "" {
				return errors.New("no GPG key given")
			}
			c, user, err := me(cmd.Context(), f)
			if err != nil {
				return err
			}
			if _, err := c.AddGPGKey(cmd.Context(), user, string(raw)); err != nil {
				return err
			}
			if f.IOStreams.IsStderrTTY() {
				fmt.Fprintf(f.IOStreams.ErrOut, "%s GPG key added to your account\n", f.IOStreams.ColorScheme().SuccessIcon())
			}
			return nil
		},
	}
}

func newCmdDelete(f *cmdutil.Factory) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete <key-id | fingerprint>",
		Short: "Delete a GPG key from your Bitbucket account",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !yes && !f.IOStreams.CanPrompt() {
				return cmdutil.FlagErrorf("--yes required when not running interactively")
			}
			ctx := cmd.Context()
			c, user, err := me(ctx, f)
			if err != nil {
				return err
			}
			keys, err := c.ListGPGKeys(ctx, user)
			if err != nil {
				return err
			}
			var key *bitbucket.GPGKey
			for i := range keys {
				if strings.EqualFold(keys[i].KeyID, args[0]) || strings.EqualFold(keys[i].Fingerprint, args[0]) {
					key = &keys[i]
				}
			}
			if key == nil {
				return fmt.Errorf("no GPG key matching %s", args[0])
			}
			if !yes {
				typed, err := f.Prompter.Input(fmt.Sprintf("Type %s to confirm deletion:", key.KeyID), "")
				if err != nil {
					return err
				}
				if !strings.EqualFold(strings.TrimSpace(typed), key.KeyID) {
					return errors.New("confirmation did not match key ID")
				}
			}
			if err := c.DeleteGPGKey(ctx, user, key.Fingerprint); err != nil {
				return err
			}
			if f.IOStreams.IsStderrTTY() {
				fmt.Fprintf(f.IOStreams.ErrOut, "%s GPG key %s deleted from your account\n", f.IOStreams.ColorScheme().SuccessIcon(), key.KeyID)
			}
			return nil
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Skip the confirmation prompt")
	return cmd
}
