package panel_test

import (
	"context"
	"fmt"
	"strings"

	"github.com/alexferl/templaui/components/panel"
)

func ExamplePanelItems() {
	box := panel.PanelItems(panel.ItemsProps{
		Heading: "Tags",
		Color:   panel.IsPrimary,
		Links: []panel.Link{
			{Label: "Go", Href: "/tags/go", IsActive: true},
			{Label: "Templ", Href: "/tags/templ"},
		},
	})

	var b strings.Builder
	if err := box.Render(context.Background(), &b); err != nil {
		panic(err)
	}
	html := b.String()

	fmt.Println(strings.Contains(html, `<nav class="panel is-primary">`))
	fmt.Println(strings.Contains(html, `<p class="panel-heading">Tags</p>`))
	fmt.Println(strings.Contains(html, `<ul class="panel-list">`))

	// Output:
	// true
	// true
	// true
}
