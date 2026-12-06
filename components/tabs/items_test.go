package tabs

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func TestTabsItems(t *testing.T) {
	tests := []struct {
		name   string
		props  ItemsProps
		expect string
	}{
		{
			name:   "Empty",
			props:  ItemsProps{},
			expect: `<div class="tabs"><ul></ul></div>`,
		},
		{
			name: "Links with current tab",
			props: ItemsProps{
				Items: []Item{
					{Label: "Pictures", Href: "/pictures"},
					{Label: "Music", Href: "/music", IsActive: true},
				},
			},
			expect: `<div class="tabs"><ul>` +
				`<li><a href="/pictures">Pictures</a></li>` +
				`<li class="is-active"><a href="/music" aria-current="page">Music</a></li>` +
				`</ul></div>`,
		},
		{
			name: "Tab without a URL renders as text",
			props: ItemsProps{
				Items: []Item{{Label: "Plain"}},
			},
			expect: `<div class="tabs"><ul><li><span>Plain</span></li></ul></div>`,
		},
		{
			name: "IsLink renders an anchor without a URL",
			props: ItemsProps{
				Items: []Item{{Label: "Scripted", IsLink: true, IsActive: true}},
			},
			expect: `<div class="tabs"><ul><li class="is-active"><a aria-current="page">Scripted</a></li></ul></div>`,
		},
		{
			name: "List alignment on the ul",
			props: ItemsProps{
				ListAlignment: IsListCenter,
				Items:         []Item{{Label: "One", Href: "/one"}},
			},
			expect: `<div class="tabs"><ul class="is-center"><li><a href="/one">One</a></li></ul></div>`,
		},
		{
			name: "Props pass through to the container",
			props: ItemsProps{
				ID:          "sheet-tabs",
				Class:       []string{"custom"},
				Alignment:   IsCentered,
				Size:        IsSmall,
				IsFullwidth: true,
				IsBoxed:     true,
				IsToggle:    true,
				Attributes:  templ.Attributes{"data-role": "tabs"},
				Items:       []Item{{Label: "One", Href: "/one"}},
			},
			expect: `<div id="sheet-tabs" class="tabs is-small is-centered is-boxed is-toggle is-fullwidth custom" data-role="tabs"><ul>` +
				`<li><a href="/one">One</a></li>` +
				`</ul></div>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf strings.Builder
			if err := TabsItems(tt.props).Render(context.Background(), &buf); err != nil {
				t.Fatalf("render failed: %v", err)
			}
			got := strings.TrimSpace(buf.String())
			if got != tt.expect {
				t.Errorf("expected:\n%s\ngot:\n%s", tt.expect, got)
			}
		})
	}
}
