package navbar

import (
	"context"
	"io"
	"reflect"

	"github.com/a-h/templ"

	propsutil "github.com/alexferl/templaui/internal/props"
)

// NavbarBurger renders mobile hamburger menu toggles.
//
// This component renders Bulma's .navbar-burger class as an anchor element,
// which creates the hamburger icon for mobile menu toggling. Includes
// proper ARIA attributes for accessibility and controls the navbar menu
// visibility on mobile devices through JavaScript interaction.
//
// Bulma draws the hamburger from four <span> children. The component
// renders them (hidden from screen readers) when no children are supplied,
// so the toggle is visible out of the box; pass children to replace them.
//
// Bulma documents the burger as an anchor with role="button" and
// tabindex="0"; without the tabindex it cannot be reached with the keyboard.
// When IsInteractive is set the script also activates it on Enter and Space.
func NavbarBurger(props ...NavbarBurgerProps) templ.Component {
	p := propsutil.First(props...)
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return navbarBurger(p, hasChildren(ctx)).Render(ctx, w)
	})
}

// hasChildren reports whether ctx carries children supplied by the caller.
//
// templ.GetChildren never returns nil: it returns NopComponent as the
// sentinel for "no children", and templ clears the children from the context
// before a component body runs, so a template body cannot make this
// distinction itself. ComponentFunc is a function type, which is not
// comparable, so identity is checked with the code pointer. Any other
// component type is not the sentinel.
func hasChildren(ctx context.Context) bool {
	children := templ.GetChildren(ctx)
	if reflect.TypeOf(children) != reflect.TypeOf(templ.NopComponent) {
		return true
	}
	return reflect.ValueOf(children).Pointer() != reflect.ValueOf(templ.NopComponent).Pointer()
}
