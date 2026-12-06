package helpers

import style "github.com/alexferl/templaui/internal/style"

// Theme represents Bulma's color scheme classes.
//
// Bulma defines the same scheme through the data-theme attribute and the
// theme-light and theme-dark classes. The attribute is meant for the html
// element; the classes can be applied to any element to nest one scheme
// inside another. TemplaUI's Themed component uses these values, and they
// can be passed in a component's Class field:
//
//	@templaui.Themed(templaui.ThemedProps{Theme: helpers.ThemeDark}) {
//		@card.Card() { ... }
//	}
type Theme = style.Theme

const (
	ThemeLight Theme = style.ThemeLight // Force the light scheme
	ThemeDark  Theme = style.ThemeDark  // Force the dark scheme
)
