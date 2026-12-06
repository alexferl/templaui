package style

// Color is a Bulma color modifier such as is-primary or is-danger.
//
// Not every component supports every color: form controls are limited to
// the semantic colors, and only some components render is-text. The type
// itself is shared so a color can be passed around without knowing which
// component it came from.
type Color string

const (
	IsBlack   Color = "is-black"   // Black
	IsDanger  Color = "is-danger"  // Danger/error (red)
	IsDark    Color = "is-dark"    // Dark
	IsInfo    Color = "is-info"    // Info (blue)
	IsLight   Color = "is-light"   // Light
	IsLink    Color = "is-link"    // Link
	IsPrimary Color = "is-primary" // Primary (brand color)
	IsSuccess Color = "is-success" // Success (green)
	IsText    Color = "is-text"    // Text-only
	IsWarning Color = "is-warning" // Warning (yellow)
	IsWhite   Color = "is-white"   // White
)

// Size is a Bulma size modifier such as is-small or is-large.
//
// Components that support additional sizes (is-fullheight, is-halfheight,
// and so on) declare those locally.
type Size string

const (
	IsSmall  Size = "is-small"  // Small
	IsNormal Size = "is-normal" // Normal (default)
	IsMedium Size = "is-medium" // Medium
	IsLarge  Size = "is-large"  // Large
)

// Alignment is a Bulma alignment modifier for grouped components.
type Alignment string

const (
	IsCentered Alignment = "is-centered" // Center aligned
	IsRight    Alignment = "is-right"    // Right aligned
)

// GroupSize is a Bulma size modifier for grouped elements.
type GroupSize string

const (
	AreSmall  GroupSize = "are-small"  // Small group items
	AreMedium GroupSize = "are-medium" // Medium group items
	AreLarge  GroupSize = "are-large"  // Large group items
)

// Variant is a light or dark variant of a component's color.
type Variant string

const (
	IsLightVariant Variant = "is-light" // Light variant
	IsDarkVariant  Variant = "is-dark"  // Dark variant
)

// Theme is a Bulma color scheme applied to a subtree.
//
// Bulma defines both a data-theme attribute and the theme-light and
// theme-dark classes for every scheme. The classes let an element nest a
// scheme inside a page that uses another one:
//
//	<article class="theme-dark">...</article>
type Theme string

const (
	ThemeLight Theme = "theme-light" // Force the light scheme
	ThemeDark  Theme = "theme-dark"  // Force the dark scheme
)
