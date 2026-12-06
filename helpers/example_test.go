package helpers_test

import (
	"fmt"

	"github.com/alexferl/templaui/helpers"
)

func ExampleThemeDark() {
	// The theme classes can be passed through any component's Class field.
	// templaui.Themed wraps this in a component with a typed Theme option.
	fmt.Println(string(helpers.ThemeDark))
	fmt.Println(string(helpers.ThemeLight))

	// Output:
	// theme-dark
	// theme-light
}
