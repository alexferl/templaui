package navbar_test

import (
	"context"
	"fmt"
	"strings"

	"github.com/alexferl/templaui/components/navbar"
)

func ExampleNavbar() {
	nav := navbar.Navbar(navbar.NavbarProps{AriaLabel: "Main navigation"})
	var b strings.Builder
	if err := nav.Render(context.Background(), &b); err != nil {
		panic(err)
	}
	html := b.String()

	fmt.Println(strings.HasPrefix(html, "<nav ") && strings.Contains(html, `class="navbar"`))
	fmt.Println(strings.Contains(html, `role="navigation"`))
	fmt.Println(strings.Contains(html, `aria-label="Main navigation"`))

	// Output:
	// true
	// true
	// true
}

func ExampleNavbarTabs() {
	tabs := navbar.NavbarTabs()
	var b strings.Builder
	if err := tabs.Render(context.Background(), &b); err != nil {
		panic(err)
	}

	fmt.Println(b.String())

	// Output:
	// <div class="navbar-tabs"></div>
}

func ExampleNavbarContent() {
	content := navbar.NavbarContent()
	var b strings.Builder
	if err := content.Render(context.Background(), &b); err != nil {
		panic(err)
	}

	fmt.Println(b.String())

	// Output:
	// <div class="navbar-content"></div>
}

func ExampleNavbarBurger() {
	// The burger is keyboard reachable by default (tabindex="0"): it is an
	// anchor with role="button".
	burger := navbar.NavbarBurger(navbar.NavbarBurgerProps{
		IsInteractive: true,
		TargetID:      "site-menu",
	})
	var b strings.Builder
	if err := burger.Render(context.Background(), &b); err != nil {
		panic(err)
	}
	html := b.String()

	fmt.Println(strings.Contains(html, `tabindex="0"`))
	fmt.Println(strings.Contains(html, `aria-controls="site-menu"`))
	fmt.Println(strings.Contains(html, `aria-expanded="false"`))
	fmt.Println(strings.Contains(html, `onclick=`))

	// Output:
	// true
	// true
	// true
	// true
}
