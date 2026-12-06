package templaui_test

import (
	"context"
	"fmt"
	"strings"

	"github.com/a-h/templ"
	"github.com/alexferl/templaui"
)

// render returns the HTML a component produces. Examples assert on the
// features they describe rather than on exact markup, which the component
// tests cover.
func render(c templ.Component) string {
	return renderCtx(context.Background(), c)
}

func renderCtx(ctx context.Context, c templ.Component) string {
	var b strings.Builder
	if err := c.Render(ctx, &b); err != nil {
		panic(err)
	}
	return b.String()
}

func ExampleDocument() {
	// Document renders a complete page and loads Bulma from the CDN.
	page := templaui.Document(templaui.DocumentProps{
		Title:       "My App",
		Description: "Built with TemplaUI",
	})
	html := render(page)

	fmt.Println(strings.HasPrefix(html, "<!doctype html>"))
	fmt.Println(strings.Contains(html, "<title>My App</title>"))
	fmt.Println(strings.Contains(html, `name="description" content="Built with TemplaUI"`))
	fmt.Println(strings.Contains(html, "cdnjs.cloudflare.com/ajax/libs/bulma"))

	// Output:
	// true
	// true
	// true
	// true
}

func ExampleDocument_dataTheme() {
	// Leave DataTheme empty to follow the visitor's system preference, or
	// set it to force a scheme for the whole page.
	dark := render(templaui.Document(templaui.DocumentProps{DataTheme: "dark"}))
	fmt.Println(strings.Contains(dark, `<html lang="en" data-theme="dark">`))

	// Output:
	// true
}

func ExampleThemed() {
	// Themed applies a scheme to a subtree, for example a dark card on a
	// light page. In a templ file the children are nested normally:
	//
	//	@templaui.Themed(templaui.ThemedProps{Theme: templaui.SchemeDark}) {
	//		@card.Card() { ... }
	//	}
	ctx := templ.WithChildren(context.Background(), templ.Raw("<p>Always dark</p>"))
	html := renderCtx(ctx, templaui.Themed(templaui.ThemedProps{Theme: templaui.SchemeDark}))

	fmt.Println(html)

	// Output:
	// <div class="theme-dark"><p>Always dark</p></div>
}

func ExampleTheme() {
	// Theme overrides Bulma's CSS variables. Pass it to Document as head
	// content so it is emitted after Bulma's stylesheet:
	//
	//	@templaui.Document(
	//		templaui.DocumentProps{Title: "Themed App"},
	//		templaui.Theme(templaui.ThemeProps{Primary: templaui.MustHex("#00d1b2")}),
	//	)
	css := templaui.ThemeCSS(templaui.ThemeProps{Primary: templaui.MustHex("#00d1b2")})
	fmt.Println(strings.Contains(css, "--bulma-primary-h"))

	// Output:
	// true
}

func ExampleThemeCSS() {
	// ThemeCSS returns the same rules Theme renders inline, for servers
	// whose CSP forbids inline styles. Write it to a file and link it.
	css := templaui.ThemeCSS(templaui.ThemeProps{
		Selector:   "[data-theme=dark]",
		Primary:    templaui.HSL(12, 100, 60),
		FontFamily: "Inter, sans-serif",
	})
	fmt.Println(strings.Contains(css, "[data-theme=dark]"))
	fmt.Println(strings.Contains(css, "--bulma-primary-h: 12"))

	// Output:
	// true
	// true
}

func ExampleHSL() {
	c := templaui.HSL(171, 100, 41)
	fmt.Println(c.H(), c.S(), c.L())

	// Output:
	// 171 100 41
}

func ExampleParseHex() {
	c, err := templaui.ParseHex("#00d1b2")
	if err != nil {
		panic(err)
	}
	fmt.Println(c.H(), c.S(), c.L())

	// Output:
	// 171.1 100 41
}
