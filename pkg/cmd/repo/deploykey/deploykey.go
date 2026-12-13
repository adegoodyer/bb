// Package deploykey is `bb repo deploy-key`.
package deploykey

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/cli/go-gh/v2/pkg/tableprinter"
	"github.com/cli/go-gh/v2/pkg/text"
	"github.com/spf13/cobra"
)

func NewCmdDeployKey(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "deploy-key <command>",
		Short: "Manage deploy keys in a repository",
		Long: heredoc.Doc(`
			Manage a repository's deploy keys: read-only SSH keys for automation.

			Managing deploy keys, including listing them, requires the
			admin:repository:bitbucket scope; adding one also needs write:ssh-key:bitbucket.
		`),
	}
	cmdutil.EnableRepoOverride(cmd, f)
	cmd.AddCommand(newCmdList(f), newCmdAdd(f), newCmdDelete(f))
	return cmd
}

func client(f *cmdutil.Factory) (*bitbucket.Client, bbrepo.Repo, error) {
	repo, err := f.BaseRepo()
	if err != nil {
		return nil, bbrepo.Repo{}, err
	}
	httpClient, err := f.HttpClient(repo.Workspace)
	if err != nil {
		return nil, bbrepo.Repo{}, err
	}
	return bitbucket.NewClient(httpClient), repo, nil
}

var jsonFields = []string{"createdAt", "id", "key", "lastUsed", "readOnly", "title"}

type keyExport struct{ bitbucket.DeployKey }

func (k keyExport) ExportData(fields []string) map[string]any {
	data := map[string]any{}
	for _, f := range fields {
		switch f {
		case "createdAt":
			data[f] = k.AddedOn.UTC().Format(time.RFC3339)
		case "id":
			data[f] = k.ID
		case "key":
			data[f] = k.Key
		case "lastUsed":
			if k.LastUsed != nil {
				data[f] = k.LastUsed.UTC().Format(time.RFC3339)
			} else {
				data[f] = nil
			}
		case "readOnly":
			data[f] = true
		case "title":
			data[f] = k.Label
		}
	}
	return data
}

func newCmdList(f *cmdutil.Factory) *cobra.Command {
	var exporter *cmdutil.Exporter
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List deploy keys in a repository",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			c, repo, err := client(f)
			if err != nil {
				return err
			}
			keys, err := c.ListDeployKeys(cmd.Context(), repo.Workspace, repo.Name)
			if err != nil {
				return err
			}
			ios := f.IOStreams
			if exporter != nil {
				out := make([]cmdutil.Exportable, len(keys))
				for i := range keys {
					out[i] = keyExport{keys[i]}
				}
				return exporter.Write(ios, out)
			}
			if len(keys) == 0 {
				return cmdutil.NewNoResultsError("no deploy keys found in " + repo.FullName())
			}
			isTTY := ios.IsStdoutTTY()
			cs := ios.ColorScheme()
			now := time.Now()
			tp := tableprinter.New(ios.Out, isTTY, ios.TerminalWidth())
			tp.AddHeader([]string{"ID", "TITLE", "TYPE", "KEY", "CREATED AT", "LAST USED"})
			for _, k := range keys {
				tp.AddField(strconv.Itoa(k.ID))
				tp.AddField(k.Label, tableprinter.WithColor(cs.Bold))
				tp.AddField("read-only")
				if isTTY {
					tp.AddField(cmdutil.ShortSSHKey(k.Key))
					tp.AddField(text.RelativeTimeAgo(now, k.AddedOn), tableprinter.WithColor(cs.Muted))
					used := "never"
					if k.LastUsed != nil {
						used = text.RelativeTimeAgo(now, *k.LastUsed)
					}
					tp.AddField(used, tableprinter.WithColor(cs.Muted))
				} else {
					tp.AddField(k.Key)
					tp.AddField(k.AddedOn.UTC().Format(time.RFC3339))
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
	cmdutil.AddJSONFlags(cmd, &exporter, jsonFields)
	return cmd
}

func newCmdAdd(f *cmdutil.Factory) *cobra.Command {
	var title string
	var allowWrite bool
	cmd := &cobra.Command{
		Use:   "add <key-file>",
		Short: "Add a deploy key to a repository",
		Long: heredoc.Doc(`
			Add a deploy key to a repository.

			The key is read from the file, or standard input when the file is "-".
			The title defaults to the key's comment. Bitbucket deploy keys are read-only.
		`),
		Example: heredoc.Doc(`
			# generate a key pair and add the public key
			$ ssh-keygen -t ed25519 -C "ci" -f ~/.ssh/widgets_deploy
			$ bb repo deploy-key add ~/.ssh/widgets_deploy.pub
		`),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if allowWrite {
				return cmdutil.FlagErrorf("Bitbucket deploy keys are read-only; for write access, use a repository access token")
			}
			var raw []byte
			var err error
			if args[0] == "-" {
				raw, err = io.ReadAll(f.IOStreams.In)
			} else {
				raw, err = os.ReadFile(args[0])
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
			c, repo, err := client(f)
			if err != nil {
				return err
			}
			if _, err := c.AddDeployKey(cmd.Context(), repo.Workspace, repo.Name, key, title); err != nil {
				return err
			}
			if ios := f.IOStreams; ios.IsStdoutTTY() {
				cs := ios.ColorScheme()
				fmt.Fprintf(ios.Out, "%s Deploy key added to %s\n", cs.SuccessIcon(), cs.Bold(repo.FullName()))
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&title, "title", "t", "", "Title of the new key")
	cmd.Flags().BoolVarP(&allowWrite, "allow-write", "w", false, "Allow write access for the key (not supported by Bitbucket)")
	return cmd
}

func newCmdDelete(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "delete <key-id>",
		Short: "Delete a deploy key from a repository",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("invalid deploy key ID %q; see bb repo deploy-key list", args[0])
			}
			c, repo, err := client(f)
			if err != nil {
				return err
			}
			if err := c.DeleteDeployKey(cmd.Context(), repo.Workspace, repo.Name, id); err != nil {
				return err
			}
			if ios := f.IOStreams; ios.IsStdoutTTY() {
				cs := ios.ColorScheme()
				fmt.Fprintf(ios.Out, "%s Deploy key deleted from %s\n", cs.SuccessIcon(), cs.Bold(repo.FullName()))
			}
			return nil
		},
	}
}
