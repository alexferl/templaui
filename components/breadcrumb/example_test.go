package breadcrumb_test

import (
	"context"
	"fmt"
	"strings"

	"github.com/alexferl/templaui/components/breadcrumb"
)

func ExampleBreadcrumbItems() {
	trail := breadcrumb.BreadcrumbItems(breadcrumb.ItemsProps{
		Items: []breadcrumb.Item{
			{Label: "Home", Href: "/"},
			{Label: "Components", Href: "/components"},
			{Label: "Breadcrumb", IsActive: true},
		},
	})

	var b strings.Builder
	if err := trail.Render(context.Background(), &b); err != nil {
		panic(err)
	}
	html := b.String()

	fmt.Println(strings.Contains(html, `<nav class="breadcrumb"`))
	fmt.Println(strings.Contains(html, `aria-label="breadcrumbs"`))
	fmt.Println(strings.Contains(html, `<a href="/components">Components</a>`))
	fmt.Println(strings.Contains(html, `<li class="is-active"><a aria-current="page">Breadcrumb</a></li>`))

	// Output:
	// true
	// true
	// true
	// true
}
