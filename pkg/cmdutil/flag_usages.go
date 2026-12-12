package cmdutil

import (
	"fmt"
	"strings"

	"github.com/spf13/pflag"
)

// FlagUsages formats a flag set's help in gh's layout. bb formats this itself
// rather than calling pflag's FlagUsages, whose layout changes between
// releases (1.1.0 added "[=true|false]" to every boolean flag).
func FlagUsages(fs *pflag.FlagSet) string {
	type row struct{ left, right string }
	var rows []row
	width := 0
	fs.VisitAll(func(f *pflag.Flag) {
		if f.Hidden {
			return
		}
		left := "      --" + f.Name
		if f.Shorthand != "" && f.ShorthandDeprecated == "" {
			left = fmt.Sprintf("  -%s, --%s", f.Shorthand, f.Name)
		}
		varname, usage := unquoteUsage(f)
		if varname != "" {
			left += " " + varname
		}
		left += optionalValue(f)

		if !defaultIsZero(f) {
			if f.Value.Type() == "string" {
				usage += fmt.Sprintf(" (default %q)", f.DefValue)
			} else {
				usage += fmt.Sprintf(" (default %s)", f.DefValue)
			}
		}
		if f.Deprecated != "" {
			usage += fmt.Sprintf(" (DEPRECATED: %s)", f.Deprecated)
		}
		width = max(width, len(left))
		rows = append(rows, row{left, usage})
	})

	var b strings.Builder
	for _, r := range rows {
		pad := strings.Repeat(" ", width-len(r.left)+3)
		usage := strings.ReplaceAll(r.right, "\n", "\n"+strings.Repeat(" ", width+3))
		b.WriteString(r.left + pad + usage + "\n")
	}
	return b.String()
}

// unquoteUsage takes a flag's value name from the first `quoted` word of its
// usage, else from its type, as gh shows it (pflag 1.1.0 drops it for bools).
func unquoteUsage(f *pflag.Flag) (name, usage string) {
	if i := strings.IndexByte(f.Usage, '`'); i >= 0 {
		if j := strings.IndexByte(f.Usage[i+1:], '`'); j >= 0 {
			name = f.Usage[i+1 : i+1+j]
			return name, f.Usage[:i] + name + f.Usage[i+j+2:]
		}
	}
	switch t := f.Value.Type(); t {
	case "bool", "boolfunc":
		return "", f.Usage
	case "func":
		return "value", f.Usage
	case "float64", "int64", "uint64":
		return strings.TrimSuffix(t, "64"), f.Usage
	case "stringSlice", "intSlice", "uintSlice", "boolSlice":
		return strings.TrimSuffix(t, "Slice") + "s", f.Usage
	default:
		return t, f.Usage
	}
}

func isBool(f *pflag.Flag) bool {
	if b, ok := f.Value.(interface{ IsBoolFlag() bool }); ok && b.IsBoolFlag() {
		return true
	}
	return f.Value.Type() == "bool"
}

// optionalValue shows the value a flag takes when given without one, where
// that isn't obvious (a bool flag defaulting to true is).
func optionalValue(f *pflag.Flag) string {
	if f.NoOptDefVal == "" {
		return ""
	}
	switch f.Value.Type() {
	case "string":
		return `[="` + f.NoOptDefVal + `"]`
	case "bool", "boolfunc":
		if f.NoOptDefVal == "true" {
			return ""
		}
	case "count":
		if f.NoOptDefVal == "+1" {
			return ""
		}
	}
	return fmt.Sprintf("[=%s]", f.NoOptDefVal)
}

func defaultIsZero(f *pflag.Flag) bool {
	if isBool(f) {
		return f.DefValue == "false" || f.DefValue == ""
	}
	switch t := f.Value.Type(); {
	case t == "duration":
		return f.DefValue == "0" || f.DefValue == "0s"
	case t == "string":
		return f.DefValue == ""
	case t == "ip" || t == "ipMask" || t == "ipNet":
		return f.DefValue == "<nil>"
	case strings.HasSuffix(t, "Slice") || strings.HasSuffix(t, "Array"):
		return f.DefValue == "[]"
	}
	switch f.DefValue {
	case "false", "<nil>", "", "0":
		return true
	}
	return false
}
