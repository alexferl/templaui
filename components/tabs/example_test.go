package tabs_test

import (
	"context"
	"fmt"
	"strings"

	"github.com/alexferl/templaui/components/tabs"
)

func ExampleTabsItems() {
	bar := tabs.TabsItems(tabs.ItemsProps{
		IsBoxed: true,
		Items: []tabs.Item{
			{Label: "Pictures", Href: "/pictures"},
			{Label: "Music", Href: "/music", IsActive: true},
		},
	})

	var b strings.Builder
	if err := bar.Render(context.Background(), &b); err != nil {
		panic(err)
	}
	html := b.String()

	fmt.Println(strings.Contains(html, `<div class="tabs is-boxed">`))
	fmt.Println(strings.Contains(html, `<li class="is-active"><a href="/music" aria-current="page">Music</a></li>`))

	// Output:
	// true
	// true
}
