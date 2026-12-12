package iostreams

import "fmt"

// ColorScheme mirrors gh's: icons and colours, plain when colour is off.
type ColorScheme struct{ enabled bool }

func (s *IOStreams) ColorScheme() *ColorScheme { return &ColorScheme{enabled: s.color} }

func (c *ColorScheme) wrap(code, t string) string {
	if !c.enabled {
		return t
	}
	return fmt.Sprintf("\x1b[%sm%s\x1b[0m", code, t)
}

func (c *ColorScheme) Bold(t string) string    { return c.wrap("1", t) }
func (c *ColorScheme) Red(t string) string     { return c.wrap("0;31", t) }
func (c *ColorScheme) Green(t string) string   { return c.wrap("0;32", t) }
func (c *ColorScheme) Yellow(t string) string  { return c.wrap("0;33", t) }
func (c *ColorScheme) Cyan(t string) string    { return c.wrap("0;36", t) }
func (c *ColorScheme) Gray(t string) string    { return c.wrap("0;90", t) }
func (c *ColorScheme) Muted(t string) string   { return c.Gray(t) }
func (c *ColorScheme) SuccessIcon() string     { return c.Green("✓") }
func (c *ColorScheme) WarningIcon() string     { return c.Yellow("!") }
func (c *ColorScheme) FailureIcon() string     { return c.Red("X") }
func (c *ColorScheme) Magenta(t string) string { return c.wrap("0;35", t) }
