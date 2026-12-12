// Package sshkey is `bb ssh-key`.
package sshkey

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/cli/go-gh/v2/pkg/tableprinter"
	"github.com/cli/go-gh/v2/pkg/text"
	"github.com/spf13/cobra"
)

func NewCmdSSHKey(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ssh-key <command>",
		Short: "Manage SSH keys",
		Long:  "Manage the SSH keys registered with your Bitbucket account.",
	}
	cmd.AddCommand(newCmdList(f), newCmdAdd(f), newCmdDelete(f))
	return cmd
}

// me returns an API client and the current user's UUID (keys live under /users/{uuid}).
func me(ctx context.Context, f *cmdutil.Factory) (*bitbucket.Client, string, error) {
	httpClient, err := f.HttpClient()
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

func displayID(uuid string) string { return strings.Trim(uuid, "{}") }

// shortKey keeps the key type and the ends of the base64 body.
func shortKey(key string) string {
	typ, body, ok := strings.Cut(key, " ")
	if !ok {
		return key
	}
	body, _, _ = strings.Cut(body, " ")
	if len(body) <= 20 {
		return key
	}
	return fmt.Sprintf("%s %s…%s", typ, body[:10], body[len(body)-6:])
}

func newCmdList(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List SSH keys in your Bitbucket account",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			c, user, err := me(cmd.Context(), f)
			if err != nil {
				return err
			}
			keys, err := c.ListSSHKeys(cmd.Context(), user)
			if err != nil {
				return err
			}
			if len(keys) == 0 {
				return cmdutil.NewNoResultsError("no SSH keys present in the Bitbucket account")
			}
			ios := f.IOStreams
			isTTY := ios.IsStdoutTTY()
			cs := ios.ColorScheme()
			now := time.Now()
			tp := tableprinter.New(ios.Out, isTTY, ios.TerminalWidth())
			tp.AddHeader([]string{"TITLE", "ID", "KEY", "ADDED", "LAST USED"})
			for _, k := range keys {
				tp.AddField(k.Label, tableprinter.WithColor(cs.Bold))
				tp.AddField(displayID(k.UUID))
				if isTTY {
					tp.AddField(shortKey(k.Key))
					tp.AddField(text.RelativeTimeAgo(now, k.CreatedOn), tableprinter.WithColor(cs.Muted))
					used := "never"
					if k.LastUsed != nil {
						used = text.RelativeTimeAgo(now, *k.LastUsed)
					}
					tp.AddField(used, tableprinter.WithColor(cs.Muted))
				} else {
					tp.AddField(k.Key)
					tp.AddField(k.CreatedOn.UTC().Format(time.RFC3339))
					used := ""
					if k.LastUsed != nil {
						used = k.LastUsed.UTC().Format(time.RFC3339)
					}
					tp.AddField(used)
				}
				tp.EndRow()
			}
			return tp.Render()
		},
	}
}

func newCmdAdd(f *cmdutil.Factory) *cobra.Command {
	var title, keyType string
	cmd := &cobra.Command{
		Use:   "add [<key-file>]",
		Short: "Add an SSH key to your Bitbucket account",
		Long: heredoc.Doc(`
			Add an SSH public key to your Bitbucket account.

			The key is read from the file, or standard input when the file is "-" or omitted.
			The title defaults to the key's comment.
		`),
		Example: heredoc.Doc(`
			$ bb ssh-key add ~/.ssh/id_ed25519.pub
			$ bb ssh-key add ~/.ssh/id_ed25519.pub --title "Work laptop"
		`),
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if keyType != "" && keyType != "authentication" {
				return cmdutil.FlagErrorf("Bitbucket SSH keys are for authentication only; `--type %s` is not supported", keyType)
			}
			path := "-"
			if len(args) > 0 {
				path = args[0]
			}
			var raw []byte
			var err error
			if path == "-" {
				raw, err = io.ReadAll(f.IOStreams.In)
			} else {
				raw, err = os.ReadFile(path)
			}
			if err != nil {
				return err
			}
			key := strings.TrimSpace(string(raw))
			if key == "" {
				return errors.New("no SSH key given")
			}
			if title == "" {
				if fields := strings.Fields(key); len(fields) >= 3 {
					title = strings.Join(fields[2:], " ")
				}
			}
			c, user, err := me(cmd.Context(), f)
			if err != nil {
				return err
			}
			if _, err := c.AddSSHKey(cmd.Context(), user, key, title); err != nil {
				return err
			}
			if f.IOStreams.IsStderrTTY() {
				fmt.Fprintf(f.IOStreams.ErrOut, "%s Public key added to your account\n", f.IOStreams.ColorScheme().SuccessIcon())
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&title, "title", "t", "", "Title for the new key")
	cmd.Flags().StringVar(&keyType, "type", "", "Type of the ssh key: only {authentication} is supported")
	return cmd
}

func newCmdDelete(f *cmdutil.Factory) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete an SSH key from your Bitbucket account",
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
			keys, err := c.ListSSHKeys(ctx, user)
			if err != nil {
				return err
			}
			var key *bitbucket.SSHKey
			for i := range keys {
				if displayID(keys[i].UUID) == displayID(args[0]) {
					key = &keys[i]
				}
			}
			if key == nil {
				return fmt.Errorf("no SSH key with ID %s", args[0])
			}
			if !yes {
				typed, err := f.Prompter.Input(fmt.Sprintf("Type %s to confirm deletion:", key.Label), "")
				if err != nil {
					return err
				}
				if strings.TrimSpace(typed) != key.Label {
					return errors.New("confirmation did not match key title")
				}
			}
			if err := c.DeleteSSHKey(ctx, user, key.UUID); err != nil {
				return err
			}
			if f.IOStreams.IsStderrTTY() {
				fmt.Fprintf(f.IOStreams.ErrOut, "%s SSH key %q (%s) deleted from your account\n", f.IOStreams.ColorScheme().SuccessIcon(), key.Label, displayID(key.UUID))
			}
			return nil
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Skip the confirmation prompt")
	return cmd
}
