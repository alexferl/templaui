package templaui

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func TestHSL(t *testing.T) {
	c := HSL(-30, 150, -5)
	if c.H() != 330 || c.S() != 100 || c.L() != 0 {
		t.Errorf("HSL(-30, 150, -5) = %+v, want hue 330, saturation 100, lightness 0", c)
	}

	c = HSL(390, -1, 120)
	if c.H() != 30 || c.S() != 0 || c.L() != 100 {
		t.Errorf("HSL(390, -1, 120) = %+v, want hue 30, saturation 0, lightness 100", c)
	}
}

func TestParseHex(t *testing.T) {
	tests := []struct {
		input string
		want  ThemeColor
	}{
		{"#ff0000", ThemeColor{h: 0, s: 100, l: 50}},
		{"ff0000", ThemeColor{h: 0, s: 100, l: 50}},
		{"#f00", ThemeColor{h: 0, s: 100, l: 50}},
		{"#fff", ThemeColor{h: 0, s: 0, l: 100}},
		{"#f0f", ThemeColor{h: 300, s: 100, l: 50}},
		{"#00f", ThemeColor{h: 240, s: 100, l: 50}},
		{"#00d1b2", ThemeColor{h: 171.1, s: 100, l: 41}},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParseHex(tt.input)
			if err != nil {
				t.Fatalf("ParseHex(%q): %v", tt.input, err)
			}
			if got.h != tt.want.h || got.s != tt.want.s || got.l != tt.want.l {
				t.Errorf("ParseHex(%q) = %+v, want %+v", tt.input, got, tt.want)
			}
			if !got.set {
				t.Errorf("ParseHex(%q) returned an unset color", tt.input)
			}
		})
	}
}

func TestParseHexInvalid(t *testing.T) {
	for _, input := range []string{"", "#", "#12", "#12345", "#gggggg"} {
		if _, err := ParseHex(input); err == nil {
			t.Errorf("ParseHex(%q) returned no error", input)
		}
	}
}

func TestMustHexPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Hex with an invalid color did not panic")
		}
	}()
	MustHex("not-a-color")
}

func TestThemeCSS(t *testing.T) {
	got := ThemeCSS(ThemeProps{Primary: HSL(171, 100, 41)})
	want := `:root {
  --bulma-primary-h: 171deg;
  --bulma-primary-s: 100%;
  --bulma-primary-l: 41%;
}`
	if got != want {
		t.Errorf("ThemeCSS() =\n%s\nwant:\n%s", got, want)
	}
}

func TestThemeCSSAllFields(t *testing.T) {
	got := ThemeCSS(ThemeProps{
		Primary:             MustHex("#ff0000"),
		Link:                HSL(233, 100, 63),
		Info:                HSL(198, 100, 70),
		Success:             HSL(153, 53, 53),
		Warning:             HSL(42, 100, 53),
		Danger:              HSL(348, 100, 70),
		Dark:                HSL(221, 14, 21),
		Light:               HSL(221, 14, 96),
		Text:                HSL(221, 14, 29),
		RadiusSmall:         "0.25rem",
		Radius:              "0.5rem",
		RadiusMedium:        "0.75rem",
		RadiusLarge:         "1rem",
		RadiusRounded:       "9999px",
		FontFamily:          "Inter, sans-serif",
		FontFamilySecondary: "Georgia, serif",
		FontFamilyCode:      "monospace",
	})

	for _, want := range []string{
		"--bulma-primary-h: 0deg;",
		"--bulma-link-h: 233deg;",
		"--bulma-info-l: 70%;",
		"--bulma-success-s: 53%;",
		"--bulma-warning-h: 42deg;",
		"--bulma-danger-l: 70%;",
		"--bulma-dark-l: 21%;",
		"--bulma-light-l: 96%;",
		"--bulma-text-l: 29%;",
		"--bulma-radius-small: 0.25rem;",
		"--bulma-radius: 0.5rem;",
		"--bulma-radius-medium: 0.75rem;",
		"--bulma-radius-large: 1rem;",
		"--bulma-radius-rounded: 9999px;",
		"--bulma-family-primary: Inter, sans-serif;",
		"--bulma-family-secondary: Georgia, serif;",
		"--bulma-family-code: monospace;",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("ThemeCSS() is missing %q:\n%s", want, got)
		}
	}
}

func TestThemeCSSVariablesAndSelector(t *testing.T) {
	got := ThemeCSS(ThemeProps{
		Selector:   " [data-theme=dark] ",
		MediaQuery: "(prefers-color-scheme: dark)",
		Variables: map[string]string{
			"radius":        "1rem",
			"--custom-var":  "value",
			"--bulma-color": "red",
		},
	})

	for _, want := range []string{
		"@media (prefers-color-scheme: dark) {",
		"[data-theme=dark] {",
		"--bulma-radius: 1rem;",
		"--custom-var: value;",
		"--bulma-color: red;",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("ThemeCSS() is missing %q:\n%s", want, got)
		}
	}
}

func TestThemeCSSEmpty(t *testing.T) {
	if got := ThemeCSS(ThemeProps{}); got != "" {
		t.Errorf("ThemeCSS() = %q, want empty", got)
	}
}

func TestThemeRendering(t *testing.T) {
	var b strings.Builder
	ctx := templ.WithNonce(context.Background(), "n0nce")
	if err := Theme(ThemeProps{Primary: MustHex("#ff0000"), Radius: "0.5rem"}).Render(ctx, &b); err != nil {
		t.Fatalf("render failed: %v", err)
	}

	got := b.String()
	for _, want := range []string{
		`<style nonce="n0nce">`,
		":root {",
		"--bulma-primary-h: 0deg;",
		"--bulma-radius: 0.5rem;",
		"</style>",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}

	b.Reset()
	if err := Theme().Render(context.Background(), &b); err != nil {
		t.Fatalf("render failed: %v", err)
	}
	if got := b.String(); got != "" {
		t.Errorf("Theme() with no props rendered %q, want empty", got)
	}
}

func TestThemeRenderingWithoutNonce(t *testing.T) {
	var b strings.Builder
	if err := Theme(ThemeProps{Primary: HSL(171, 100, 41)}).Render(context.Background(), &b); err != nil {
		t.Fatalf("render failed: %v", err)
	}
	if got := b.String(); strings.Contains(got, "nonce=") {
		t.Errorf("unexpected nonce in:\n%s", got)
	}
}

func TestThemed(t *testing.T) {
	tests := []struct {
		name   string
		props  ThemedProps
		expect string
	}{
		{
			name:   "Default",
			props:  ThemedProps{},
			expect: `<div></div>`,
		},
		{
			name:   "Dark scheme",
			props:  ThemedProps{Theme: SchemeDark},
			expect: `<div class="theme-dark"></div>`,
		},
		{
			name:   "Light scheme",
			props:  ThemedProps{Theme: SchemeLight},
			expect: `<div class="theme-light"></div>`,
		},
		{
			name: "With ID, custom classes and attributes",
			props: ThemedProps{
				ID:         "inverted",
				Theme:      SchemeDark,
				Class:      []string{"box"},
				Attributes: templ.Attributes{"data-role": "inverted"},
			},
			expect: `<div id="inverted" class="theme-dark box" data-role="inverted"></div>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf strings.Builder
			if err := Themed(tt.props).Render(context.Background(), &buf); err != nil {
				t.Fatalf("render failed: %v", err)
			}
			got := strings.TrimSpace(buf.String())
			if got != tt.expect {
				t.Errorf("expected:\n%s\ngot:\n%s", tt.expect, got)
			}
		})
	}
}

func TestSchemeValues(t *testing.T) {
	if string(SchemeLight) != "theme-light" {
		t.Errorf("SchemeLight = %q, want %q", SchemeLight, "theme-light")
	}
	if string(SchemeDark) != "theme-dark" {
		t.Errorf("SchemeDark = %q, want %q", SchemeDark, "theme-dark")
	}
}
