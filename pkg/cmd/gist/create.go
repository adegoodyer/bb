package gist

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func newCmdCreate(f *cmdutil.Factory) *cobra.Command {
	var desc, filename, workspace string
	var public, web bool
	cmd := &cobra.Command{
		Use:     "create [<filename>... | -]",
		Aliases: []string{"new"},
		Short:   "Create a new snippet",
		Long: heredoc.Doc(`
			Create a new Bitbucket snippet with the given files.

			Snippets are private (secret) unless ` + "`--public`" + ` is given. With no files, or "-", the
			content is read from standard input; name it with ` + "`--filename`" + `.
		`),
		Example: heredoc.Doc(`
			# Create a snippet from a file
			$ bb gist create deploy.sh

			# Create a public snippet with a title
			$ bb gist create --public -d "Handy aliases" aliases.sh

			# Create a snippet from standard input
			$ kubectl get pods | bb gist create --filename pods.txt
		`),
		RunE: func(cmd *cobra.Command, args []string) error {
			files, err := readFiles(f, args, filename)
			if err != nil {
				return err
			}
			ws, err := defaultWorkspace(f, workspace)
			if err != nil {
				return err
			}
			c, err := client(f, ws)
			if err != nil {
				return err
			}
			ios := f.IOStreams
			cs := ios.ColorScheme()
			label := "with " + fmt.Sprint(len(files)) + " files"
			if len(files) == 1 {
				label = files[0].Name
			}
			if ios.IsStderrTTY() {
				fmt.Fprintf(ios.ErrOut, "- Creating gist %s\n", label)
			}
			fields := map[string]string{"is_private": fmt.Sprint(!public), "scm": "git"}
			if desc != "" {
				fields["title"] = desc
			}
			s, err := c.CreateSnippet(cmd.Context(), ws, fields, files)
			if err != nil {
				return err
			}
			if ios.IsStderrTTY() {
				vis := "secret"
				if public {
					vis = "public"
				}
				done := "Created " + vis + " gist"
				if len(files) == 1 {
					done += " " + files[0].Name
				}
				fmt.Fprintf(ios.ErrOut, "%s %s\n", cs.SuccessIcon(), done)
			}
			fmt.Fprintln(ios.Out, s.Links.HTML.Href)
			if web {
				return f.Browser.Browse(s.Links.HTML.Href)
			}
			return nil
		},
	}
	fl := cmd.Flags()
	fl.StringVarP(&desc, "desc", "d", "", "A title for this snippet")
	fl.StringVarP(&filename, "filename", "f", "", "Provide a filename to be used when reading from standard input")
	fl.BoolVarP(&public, "public", "p", false, "Make the snippet public (default: private)")
	fl.BoolVarP(&web, "web", "w", false, "Open the web browser with the created snippet")
	fl.StringVar(&workspace, "workspace", "", "Workspace to create the snippet in (default: your default workspace)")
	return cmd
}

// readFiles reads the named files, or standard input for none or "-".
func readFiles(f *cmdutil.Factory, args []string, stdinName string) ([]bitbucket.SnippetFile, error) {
	if len(args) == 0 {
		args = []string{"-"}
	}
	var files []bitbucket.SnippetFile
	for i, a := range args {
		if a == "-" {
			b, err := io.ReadAll(f.IOStreams.In)
			if err != nil {
				return nil, err
			}
			name := stdinName
			if name == "" {
				name = fmt.Sprintf("gistfile%d.txt", i)
			}
			files = append(files, bitbucket.SnippetFile{Name: name, Content: b})
			continue
		}
		b, err := os.ReadFile(a)
		if err != nil {
			return nil, fmt.Errorf("failed to read file %s: %w", a, err)
		}
		files = append(files, bitbucket.SnippetFile{Name: filepath.Base(a), Content: b})
	}
	for _, file := range files {
		if strings.TrimSpace(string(file.Content)) == "" {
			return nil, fmt.Errorf("unable to create a snippet from an empty file: %s", file.Name)
		}
	}
	return files, nil
}
