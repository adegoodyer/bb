package cmdutil

import (
	"bytes"
	"encoding/json"
	"slices"
	"sort"
	"strings"

	"github.com/adegoodyer/bb/pkg/iostreams"
	"github.com/cli/go-gh/v2/pkg/jq"
	"github.com/cli/go-gh/v2/pkg/jsonpretty"
	"github.com/cli/go-gh/v2/pkg/template"
	"github.com/spf13/cobra"
)

// JSONFieldsAnnotation holds a command's --json fields for help output.
const JSONFieldsAnnotation = "help:json-fields"

// Exporter writes --json output, applying --jq or --template.
type Exporter struct {
	fields   []string
	filter   string
	template string
}

func (e *Exporter) Fields() []string { return e.fields }

// Exportable is data that can produce a map of the requested fields.
type Exportable interface {
	ExportData(fields []string) map[string]any
}

// AddJSONFlags adds --json, --jq and --template. *target is set when --json is used.
func AddJSONFlags(cmd *cobra.Command, target **Exporter, fields []string) {
	fields = slices.Clone(fields)
	sort.Strings(fields)

	var jsonFields []string
	var filter, tmpl string
	f := cmd.Flags()
	f.StringSliceVar(&jsonFields, "json", nil, "Output JSON with the specified `fields`")
	f.StringVarP(&filter, "jq", "q", "", "Filter JSON output using a jq `expression`")
	f.StringVarP(&tmpl, "template", "t", "", "Format JSON output using a Go template; see \"bb help formatting\"")

	_ = cmd.RegisterFlagCompletionFunc("json", FixedCompletion(fields...))
	if cmd.Annotations == nil {
		cmd.Annotations = map[string]string{}
	}
	cmd.Annotations[JSONFieldsAnnotation] = strings.Join(fields, ",")

	prevFlagErr := cmd.FlagErrorFunc()
	cmd.SetFlagErrorFunc(func(c *cobra.Command, err error) error {
		if c == cmd && err.Error() == "flag needs an argument: --json" {
			return FlagErrorf("Specify one or more comma-separated fields for `--json`:\n%s", fieldList(fields))
		}
		return prevFlagErr(c, err)
	})

	prevPreRun := cmd.PreRunE
	cmd.PreRunE = func(c *cobra.Command, args []string) error {
		if prevPreRun != nil {
			if err := prevPreRun(c, args); err != nil {
				return err
			}
		}
		if len(jsonFields) == 0 {
			if filter != "" {
				return FlagErrorf("cannot use `--jq` without specifying `--json`")
			}
			if tmpl != "" {
				return FlagErrorf("cannot use `--template` without specifying `--json`")
			}
			return nil
		}
		if filter != "" && tmpl != "" {
			return FlagErrorf("only one of `--template` or `--jq` may be used")
		}
		for _, field := range jsonFields {
			if !slices.Contains(fields, field) {
				return FlagErrorf("Unknown JSON field: %q\nAvailable fields:\n%s", field, fieldList(fields))
			}
		}
		*target = &Exporter{fields: jsonFields, filter: filter, template: tmpl}
		return nil
	}
}

func fieldList(fields []string) string {
	return "  " + strings.Join(fields, "\n  ")
}

// Write exports data: an Exportable, a slice of them, or any JSON-encodable value.
func (e *Exporter) Write(ios *iostreams.IOStreams, data any) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(e.export(data)); err != nil {
		return err
	}
	out, color := ios.Out, ios.ColorEnabled()
	switch {
	case e.filter != "":
		return jq.EvaluateFormatted(&buf, out, e.filter, "  ", color)
	case e.template != "":
		t := template.New(out, ios.TerminalWidth(), color)
		if err := t.Parse(e.template); err != nil {
			return err
		}
		if err := t.Execute(&buf); err != nil {
			return err
		}
		return t.Flush()
	case color:
		return jsonpretty.Format(out, &buf, "  ", true)
	}
	_, err := out.Write(buf.Bytes())
	return err
}

func (e *Exporter) export(data any) any {
	switch v := data.(type) {
	case Exportable:
		return v.ExportData(e.fields)
	case []Exportable:
		out := make([]map[string]any, len(v))
		for i, item := range v {
			out[i] = item.ExportData(e.fields)
		}
		return out
	}
	return data
}

// WrapFieldList formats fields for the JSON FIELDS help section.
func WrapFieldList(fields []string, width int) string {
	var lines []string
	line := ""
	for i, f := range fields {
		word := f
		if i < len(fields)-1 {
			word += ","
		}
		switch {
		case line == "":
			line = word
		case len(line)+1+len(word) > width:
			lines = append(lines, line)
			line = word
		default:
			line += " " + word
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}
