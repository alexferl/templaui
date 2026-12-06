package pagination_test

import (
	"context"
	"fmt"
	"strings"

	"github.com/alexferl/templaui/components/pagination"
)

func ExamplePaginationItems() {
	nav := pagination.PaginationItems(pagination.ItemsProps{
		Current: 2,
		Total:   5,
		Href:    func(page int) string { return fmt.Sprintf("/posts?page=%d", page) },
	})

	var b strings.Builder
	if err := nav.Render(context.Background(), &b); err != nil {
		panic(err)
	}
	html := b.String()

	fmt.Println(strings.Contains(html, `<a href="/posts?page=1" class="pagination-previous">Previous</a>`))
	fmt.Println(strings.Contains(html, `<a href="/posts?page=3" class="pagination-next">Next</a>`))
	fmt.Println(strings.Contains(html, `<li><a href="/posts?page=2" class="pagination-link is-current" aria-current="page">2</a></li>`))

	// Output:
	// true
	// true
	// true
}
