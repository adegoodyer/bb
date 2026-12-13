package gist

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func fileMissing(s *bitbucket.Snippet, name string) error {
	if _, ok := s.Files[name]; ok {
		return nil
	}
	return fmt.Errorf("gist has no file %q; files: %s", name, strings.Join(s.FileNames(), ", "))
}

func newCmdEdit(f *cmdutil.Factory) *cobra.Command {
	var add, desc, filename, remove string
	cmd := &cobra.Command{
		Use:   "edit {<id> | <url>} [<filename>]",
		Short: "Edit one of your snippets",
		Long: heredoc.Doc(`
			Edit a snippet: add (` + "`--add`" + `) or remove (` + "`--remove`" + `) a file, change its title
			(` + "`--desc`" + `), or edit a file in your editor.
		`),
		Example: heredoc.Doc(`
			$ bb gist edit kypj --filename notes.md
			$ bb gist edit kypj --add extra.sh
			$ bb gist edit kypj --remove old.sh --desc "Cleaned up"
		`),
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 2 {
				filename = args[1]
			}
			return editRun(cmd.Context(), f, args[0], add, desc, filename, remove, cmd.Flags().Changed("desc"))
		},
	}
	fl := cmd.Flags()
	fl.StringVarP(&add, "add", "a", "", "Add a new file to the snippet")
	fl.StringVarP(&desc, "desc", "d", "", "New title for the snippet")
	fl.StringVarP(&filename, "filename", "f", "", "Select a file to edit")
	fl.StringVarP(&remove, "remove", "r", "", "Remove a file from the snippet")
	return cmd
}

func editRun(ctx context.Context, f *cmdutil.Factory, arg, add, desc, filename, remove string, descSet bool) error {
	r, err := parseRef(f, arg)
	if err != nil {
		return err
	}
	c, err := client(f, r.Workspace)
	if err != nil {
		return err
	}
	s, err := c.GetSnippet(ctx, r.Workspace, r.ID)
	if err != nil {
		return err
	}

	fields := map[string]string{}
	var files []bitbucket.SnippetFile
	var deletes []string
	if descSet {
		fields["title"] = desc
	}
	if add != "" {
		b, err := os.ReadFile(add)
		if err != nil {
			return fmt.Errorf("failed to read file %s: %w", add, err)
		}
		files = append(files, bitbucket.SnippetFile{Name: filepath.Base(add), Content: b})
	}
	if remove != "" {
		if err := fileMissing(s, remove); err != nil {
			return err
		}
		deletes = append(deletes, remove)
	}

	// With no other changes requested, edit a file's content in the editor.
	if add == "" && remove == "" && !descSet {
		names := s.FileNames()
		switch {
		case filename != "":
			if err := fileMissing(s, filename); err != nil {
				return err
			}
		case len(names) == 1:
			filename = names[0]
		case f.IOStreams.CanPrompt():
			i, err := f.Prompter.Select("Edit which file?", names[0], names)
			if err != nil {
				return err
			}
			filename = names[i]
		default:
			return cmdutil.FlagErrorf("unsure what file to edit; either specify --filename or run interactively")
		}
		old, err := c.SnippetFileContent(ctx, r.Workspace, r.ID, filename)
		if err != nil {
			return err
		}
		cfg, _ := f.Config()
		edited, err := cmdutil.EditText(f.IOStreams, cmdutil.EditorCommand(cfg), string(old))
		if err != nil {
			return err
		}
		if edited == string(old) {
			fmt.Fprintln(f.IOStreams.ErrOut, "No changes made.")
			return nil
		}
		files = append(files, bitbucket.SnippetFile{Name: filename, Content: []byte(edited)})
	}

	_, err = c.UpdateSnippet(ctx, r.Workspace, r.ID, fields, files, deletes)
	return err
}

func newCmdRename(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "rename {<id> | <url>} <old-filename> <new-filename>",
		Short: "Rename a file in a snippet",
		Long:  "Rename a file in a snippet. Bitbucket has no rename, so the file is deleted and re-added in one change.",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			r, err := parseRef(f, args[0])
			if err != nil {
				return err
			}
			c, err := client(f, r.Workspace)
			if err != nil {
				return err
			}
			s, err := c.GetSnippet(ctx, r.Workspace, r.ID)
			if err != nil {
				return err
			}
			oldName, newName := args[1], args[2]
			if err := fileMissing(s, oldName); err != nil {
				return err
			}
			if _, exists := s.Files[newName]; exists {
				return fmt.Errorf("gist already has a file named %q", newName)
			}
			content, err := c.SnippetFileContent(ctx, r.Workspace, r.ID, oldName)
			if err != nil {
				return err
			}
			_, err = c.UpdateSnippet(ctx, r.Workspace, r.ID, nil,
				[]bitbucket.SnippetFile{{Name: newName, Content: content}}, []string{oldName})
			return err
		},
	}
}
