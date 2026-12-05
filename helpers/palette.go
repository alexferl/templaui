package helpers

// Palette represents Bulma's color palette context modifiers.
//
// Use these constants on a container element to re-map the Bulma color
// palette variables inside it. The palette helpers (has-text-primary-00,
// has-background-primary-25, etc.) then resolve against the selected
// color instead of the theme's default primary color. This makes it
// possible to render the full 00-100 color scale for any semantic color.
type Palette string

const (
	IsPaletteBlack   Palette = "is-palette-black"   // Resolve palette helpers against black
	IsPaletteDanger  Palette = "is-palette-danger"  // Resolve palette helpers against danger
	IsPaletteDark    Palette = "is-palette-dark"    // Resolve palette helpers against dark
	IsPaletteInfo    Palette = "is-palette-info"    // Resolve palette helpers against info
	IsPaletteLight   Palette = "is-palette-light"   // Resolve palette helpers against light
	IsPaletteLink    Palette = "is-palette-link"    // Resolve palette helpers against link
	IsPalettePrimary Palette = "is-palette-primary" // Resolve palette helpers against primary
	IsPaletteSuccess Palette = "is-palette-success" // Resolve palette helpers against success
	IsPaletteText    Palette = "is-palette-text"    // Resolve palette helpers against text
	IsPaletteWarning Palette = "is-palette-warning" // Resolve palette helpers against warning
	IsPaletteWhite   Palette = "is-palette-white"   // Resolve palette helpers against white
)
