// Package org is `bb org` (alias `bb workspace`): Bitbucket workspaces.
package org

import (
	"fmt"
	"strconv"

	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/cli/go-gh/v2/pkg/tableprinter"
	"github.com/spf13/cobra"
)

func NewCmdOrg(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "org <command>",
		Aliases: []string{"workspace", "workspaces"},
		Short:   "Manage workspaces",
		Long:    "Work with Bitbucket workspaces (gh's organizations).",
	}
	cmd.AddCommand(newCmdList(f))
	return cmd
}

type workspaceExport struct {
	bitbucket.Workspace
	isDefault bool
}

func (w workspaceExport) ExportData(fields []string) map[string]any {
	data := map[string]any{}
	for _, f := range fields {
		switch f {
		case "isDefault":
			data[f] = w.isDefault
		case "name":
			data[f] = w.Name
		case "slug":
			data[f] = w.Slug
		case "uuid":
			data[f] = w.UUID
		}
	}
	return data
}

func newCmdList(f *cmdutil.Factory) *cobra.Command {
	var limit int
	var exporter *cmdutil.Exporter
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List the workspaces you belong to",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if limit < 1 {
				return cmdutil.FlagErrorf("invalid limit: %d", limit)
			}
			httpClient, err := f.HttpClient("")
			if err != nil {
				return err
			}
			all, err := bitbucket.NewClient(httpClient).UserWorkspaces(cmd.Context())
			if err != nil {
				return err
			}
			def := ""
			if cfg, err := f.Config(); err == nil {
				def = cfg.Get("default_workspace")
			}
			shown := all
			if len(shown) > limit {
				shown = shown[:limit]
			}
			items := make([]workspaceExport, len(shown))
			for i, w := range shown {
				items[i] = workspaceExport{Workspace: w, isDefault: w.Slug == def}
			}
			ios := f.IOStreams
			if exporter != nil {
				out := make([]cmdutil.Exportable, len(items))
				for i := range items {
					out[i] = items[i]
				}
				return exporter.Write(ios, out)
			}
			if len(items) == 0 {
				return cmdutil.NewNoResultsError("you don't belong to any workspaces")
			}
			isTTY := ios.IsStdoutTTY()
			if isTTY {
				fmt.Fprintf(ios.Out, "\nShowing %d of %d workspaces\n\n", len(items), len(all))
			}
			tp := tableprinter.New(ios.Out, isTTY, ios.TerminalWidth())
			tp.AddHeader([]string{"SLUG", "NAME", "DEFAULT"})
			for _, w := range items {
				tp.AddField(w.Slug, tableprinter.WithColor(ios.ColorScheme().Bold))
				tp.AddField(w.Name)
				switch {
				case !isTTY:
					tp.AddField(strconv.FormatBool(w.isDefault))
				case w.isDefault:
					tp.AddField("✓", tableprinter.WithColor(ios.ColorScheme().Green))
				default:
					tp.AddField("")
				}
				tp.EndRow()
			}
			return tp.Render()
		},
	}
	cmd.Flags().IntVarP(&limit, "limit", "L", 30, "Maximum number of workspaces to list")
	cmdutil.AddJSONFlags(cmd, &exporter, []string{"isDefault", "name", "slug", "uuid"})
	return cmd
}
