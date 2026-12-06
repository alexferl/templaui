package menu_test

import (
	"context"
	"fmt"
	"strings"

	"github.com/alexferl/templaui/components/menu"
)

func ExampleMenuItems() {
	nav := menu.MenuItems(menu.ItemsProps{
		AriaLabel: "Sections",
		Items: []menu.Item{
			{Label: "Dashboard", Href: "/dashboard", IsActive: true},
			{Label: "Settings", Href: "/settings", Children: []menu.Item{
				{Label: "Profile", Href: "/settings/profile"},
			}},
		},
	})

	var b strings.Builder
	if err := nav.Render(context.Background(), &b); err != nil {
		panic(err)
	}
	html := b.String()

	fmt.Println(strings.Contains(html, `<aside class="menu" aria-label="Sections">`))
	fmt.Println(strings.Contains(html, `<a href="/settings/profile" class="menu-item">Profile</a>`))

	// Output:
	// true
	// true
}
