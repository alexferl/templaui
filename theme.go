package templaui

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	style "github.com/alexferl/templaui/internal/style"
)

// ThemeColor is an HSL color used to override one of Bulma's theme colors.
//
// The zero value means "leave this color unchanged". Build a value with
// HSL, Hex or ParseHex.
type ThemeColor struct {
	h   float64
	s   float64
	l   float64
	set bool
}

// Scheme is a Bulma color scheme applied by Themed.
type Scheme = style.Theme

// The schemes Themed can apply to a subtree.
const (
	SchemeLight Scheme = style.ThemeLight // Light scheme
	SchemeDark  Scheme = style.ThemeDark  // Dark scheme
)

// H returns the hue in degrees.
func (c ThemeColor) H() float64 { return c.h }

// S returns the saturation in percent.
func (c ThemeColor) S() float64 { return c.s }

// L returns the lightness in percent.
func (c ThemeColor) L() float64 { return c.l }

// HSL returns a ThemeColor with the given hue (degrees) and saturation and
// lightness (percent). The hue is wrapped into [0, 360) and saturation and
// lightness are clamped to [0, 100].
func HSL(h, s, l float64) ThemeColor {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	return ThemeColor{
		h:   h,
		s:   clamp(s, 0, 100),
		l:   clamp(l, 0, 100),
		set: true,
	}
}

// ParseHex parses a #rgb or #rrggbb color into a ThemeColor.
//
// The leading # is optional.
func ParseHex(value string) (ThemeColor, error) {
	hex := strings.TrimPrefix(strings.TrimSpace(value), "#")
	switch len(hex) {
	case 3:
		// Expand #rgb to #rrggbb.
		hex = string([]byte{
			hex[0], hex[0],
			hex[1], hex[1],
			hex[2], hex[2],
		})
	case 6:
	default:
		return ThemeColor{}, fmt.Errorf("templaui: invalid hex color %q", value)
	}

	parsed, err := strconv.ParseUint(hex, 16, 32)
	if err != nil {
		return ThemeColor{}, fmt.Errorf("templaui: invalid hex color %q: %w", value, err)
	}

	r := float64(parsed>>16&0xff) / 255
	g := float64(parsed>>8&0xff) / 255
	b := float64(parsed&0xff) / 255

	max := math.Max(r, math.Max(g, b))
	min := math.Min(r, math.Min(g, b))
	l := (max + min) / 2

	var h, saturation float64
	if max != min {
		delta := max - min
		saturation = delta / (1 - math.Abs(2*l-1))
		switch max {
		case r:
			h = 60 * math.Mod((g-b)/delta, 6)
		case g:
			h = 60 * ((b-r)/delta + 2)
		default:
			h = 60 * ((r-g)/delta + 4)
		}
	}
	if h < 0 {
		h += 360
	}

	return ThemeColor{
		h:   math.Round(h*100) / 100,
		s:   math.Round(saturation*1000) / 10,
		l:   math.Round(l*1000) / 10,
		set: true,
	}, nil
}

// MustHex parses a #rgb or #rrggbb color into a ThemeColor and panics if s is
// invalid. Use ParseHex when the value is not a constant.
func MustHex(s string) ThemeColor {
	c, err := ParseHex(s)
	if err != nil {
		panic(err)
	}
	return c
}

// ThemeProps defines overrides for Bulma's CSS variables.
//
// Bulma 1.0 is themed with CSS custom properties. Theme emits those
// properties for the fields that are set, using Bulma's --bulma-<name>-h,
// -s and -l convention for colors.
type ThemeProps struct {
	// CSS selector the rule applies to. Defaults to ":root". Use another
	// selector, such as "[data-theme=dark]", to scope an override.
	Selector string

	// Wrap the rule in an @media at-rule, for example
	// "(prefers-color-scheme: dark)".
	MediaQuery string

	// Semantic colors, emitted as --bulma-<name>-h/s/l.
	Primary ThemeColor
	Link    ThemeColor
	Info    ThemeColor
	Success ThemeColor
	Warning ThemeColor
	Danger  ThemeColor
	Dark    ThemeColor
	Light   ThemeColor
	Text    ThemeColor

	// Corner radii, emitted as --bulma-radius-*.
	RadiusSmall   string
	Radius        string
	RadiusMedium  string
	RadiusLarge   string
	RadiusRounded string

	// Primary font family (--bulma-family-primary).
	FontFamily string
	// Secondary font family (--bulma-family-secondary).
	FontFamilySecondary string
	// Code and monospace font family (--bulma-family-code).
	FontFamilyCode string

	// Variables overrides any Bulma variable. Keys may omit the "--bulma-"
	// prefix; keys that already start with "--" are emitted verbatim.
	// Variables are emitted after the typed fields, sorted by key.
	Variables map[string]string
}

// ThemeCSS returns the CSS rule described by props, or an empty string when
// no variables are set.
//
// Use it to serve the theme as an external stylesheet when inline styles
// are not allowed by your Content Security Policy. Theme renders the same
// CSS in a <style> element.
func ThemeCSS(props ThemeProps) string {
	var declarations []string

	addColor := func(name string, c ThemeColor) {
		if !c.set {
			return
		}
		declarations = append(declarations,
			fmt.Sprintf("--bulma-%s-h: %sdeg;", name, formatThemeNumber(c.h)),
			fmt.Sprintf("--bulma-%s-s: %s%%;", name, formatThemeNumber(c.s)),
			fmt.Sprintf("--bulma-%s-l: %s%%;", name, formatThemeNumber(c.l)),
		)
	}
	addColor("primary", props.Primary)
	addColor("link", props.Link)
	addColor("info", props.Info)
	addColor("success", props.Success)
	addColor("warning", props.Warning)
	addColor("danger", props.Danger)
	addColor("dark", props.Dark)
	addColor("light", props.Light)
	addColor("text", props.Text)

	addValue := func(name, value string) {
		if value != "" {
			declarations = append(declarations, fmt.Sprintf("--bulma-%s: %s;", name, value))
		}
	}
	addValue("radius-small", props.RadiusSmall)
	addValue("radius", props.Radius)
	addValue("radius-medium", props.RadiusMedium)
	addValue("radius-large", props.RadiusLarge)
	addValue("radius-rounded", props.RadiusRounded)
	addValue("family-primary", props.FontFamily)
	addValue("family-secondary", props.FontFamilySecondary)
	addValue("family-code", props.FontFamilyCode)

	if len(props.Variables) > 0 {
		keys := make([]string, 0, len(props.Variables))
		for key := range props.Variables {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			name := key
			if !strings.HasPrefix(name, "--") {
				name = "--bulma-" + name
			}
			declarations = append(declarations, fmt.Sprintf("%s: %s;", name, props.Variables[key]))
		}
	}

	if len(declarations) == 0 {
		return ""
	}

	selector := strings.TrimSpace(props.Selector)
	if selector == "" {
		selector = ":root"
	}

	var b strings.Builder
	b.WriteString(selector)
	b.WriteString(" {\n")
	for _, declaration := range declarations {
		b.WriteString("  ")
		b.WriteString(declaration)
		b.WriteByte('\n')
	}
	b.WriteByte('}')

	css := b.String()
	if media := strings.TrimSpace(props.MediaQuery); media != "" {
		css = "@media " + media + " {\n" + indentCSS(css) + "\n}"
	}
	return css
}

// themeStyleTag builds the complete style element. templ treats the inside
// of a <style> element as literal CSS, so the tag is assembled here rather
// than in the template.
func themeStyleTag(props ThemeProps, nonce string) string {
	css := ThemeCSS(props)
	if css == "" {
		return ""
	}

	var b strings.Builder
	b.WriteString("<style")
	if nonce != "" {
		b.WriteString(` nonce="`)
		b.WriteString(templ.EscapeString(nonce))
		b.WriteByte('"')
	}
	b.WriteByte('>')
	b.WriteString(css)
	b.WriteString("</style>")
	return b.String()
}

func formatThemeNumber(v float64) string {
	return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64)
}

func indentCSS(css string) string {
	lines := strings.Split(css, "\n")
	for i, line := range lines {
		lines[i] = "  " + line
	}
	return strings.Join(lines, "\n")
}

func clamp(v, low, high float64) float64 {
	return math.Min(math.Max(v, low), high)
}
