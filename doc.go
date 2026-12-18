// Package templaui provides Bulma components for the templ templating
// language.
//
// TemplaUI mirrors Bulma's structure: elements, components, form controls,
// layout containers, columns and grid. Each Bulma concept has a templ
// component in a package of its own, plus a Props struct for configuration.
// Components compose, so a page is written as nested templ calls:
//
//	@templaui.Document(templaui.DocumentProps{Title: "My App"}) {
//		@container.Container() {
//			@title.Title(title.TitleProps{Size: title.Is1}) { Hello }
//		}
//	}
//
// # Configuration
//
// Every component accepts its Props as an optional variadic argument, so
// zero-argument calls render Bulma's defaults. Colors, sizes and alignments
// are shared types (see internal/style), and each package keeps its usual
// constant names, so a color from one package can be passed to another.
//
// # Self-hosting Bulma
//
// Document loads Bulma from the CDN by default. The templaui/bulma
// subpackage embeds the stylesheet and exposes it as an fs.FS for
// applications that serve assets themselves:
//
//	import "github.com/alexferl/templaui/bulma"
//
//	mux.Handle("/static/css/", http.StripPrefix("/static/css/", http.FileServerFS(bulma.FS())))
//
// Then set BulmaCSSProps.UseLocal. The default local path is
// DefaultBulmaLocalPath; set LocalPath when serving the files elsewhere. See
// the bulma package for the assets and their version.
//
// # Without JavaScript
//
// Bulma is CSS-only, and components render working markup without scripts.
// Interactive behaviours are opt-in through IsInteractive properties, which
// emit templ ComponentScripts that templ deduplicates per page and signs
// with a CSP nonce when one is set on the render context. See the
// interactive package for the exported scripts.
//
// # Theming
//
// Documents follow prefers-color-scheme by default. Set DocumentProps.DataTheme
// to force a scheme for a page, use Themed to nest a scheme inside a page, or
// use Theme to override Bulma's CSS variables.
//
// # Accessibility
//
// Components render the semantics their markup can carry: navigation
// landmarks, aria-expanded on toggles, labelled icon buttons, and focus
// management on interactive modals. Attributes passed explicitly always win
// over component defaults and are never emitted twice.
package templaui
