package breadcrumb

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func TestBreadcrumbItems(t *testing.T) {
	tests := []struct {
		name   string
		props  ItemsProps
		expect string
	}{
		{
			name:   "Empty",
			props:  ItemsProps{},
			expect: `<nav class="breadcrumb" aria-label="breadcrumbs"><ul></ul></nav>`,
		},
		{
			name: "Trail with current page",
			props: ItemsProps{
				Items: []Item{
					{Label: "Home", Href: "/"},
					{Label: "Components", Href: "/components"},
					{Label: "Breadcrumb", IsActive: true},
				},
			},
			expect: `<nav class="breadcrumb" aria-label="breadcrumbs"><ul>` +
				`<li><a href="/">Home</a></li>` +
				`<li><a href="/components">Components</a></li>` +
				`<li class="is-active"><a aria-current="page">Breadcrumb</a></li>` +
				`</ul></nav>`,
		},
		{
			name: "Active item drops its href",
			props: ItemsProps{
				Items: []Item{{Label: "Current", Href: "/current", IsActive: true}},
			},
			expect: `<nav class="breadcrumb" aria-label="breadcrumbs"><ul>` +
				`<li class="is-active"><a aria-current="page">Current</a></li>` +
				`</ul></nav>`,
		},
		{
			name: "Item without href",
			props: ItemsProps{
				Items: []Item{{Label: "Text only"}},
			},
			expect: `<nav class="breadcrumb" aria-label="breadcrumbs"><ul>` +
				`<li><a>Text only</a></li>` +
				`</ul></nav>`,
		},
		{
			name: "Props pass through to the navigation",
			props: ItemsProps{
				ID:         "trail",
				Class:      []string{"custom"},
				AriaLabel:  "You are here",
				IsCentered: true,
				IsRight:    true,
				Size:       IsLarge,
				Style:      HasArrowSeparator,
				Attributes: templ.Attributes{"data-role": "trail"},
				Items:      []Item{{Label: "Home", Href: "/"}},
			},
			expect: `<nav id="trail" class="breadcrumb is-centered is-right is-large has-arrow-separator custom" aria-label="You are here" data-role="trail"><ul>` +
				`<li><a href="/">Home</a></li>` +
				`</ul></nav>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf strings.Builder
			if err := BreadcrumbItems(tt.props).Render(context.Background(), &buf); err != nil {
				t.Fatalf("render failed: %v", err)
			}
			got := strings.TrimSpace(buf.String())
			if got != tt.expect {
				t.Errorf("expected:\n%s\ngot:\n%s", tt.expect, got)
			}
		})
	}
}
