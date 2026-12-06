package panel

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func TestPanelList(t *testing.T) {
	tests := []struct {
		name   string
		props  PanelListProps
		expect string
	}{
		{
			name:   "Default",
			props:  PanelListProps{},
			expect: `<ul class="panel-list"></ul>`,
		},
		{
			name:   "With ID, classes and attributes",
			props:  PanelListProps{ID: "links", Class: []string{"custom"}, Attributes: templ.Attributes{"data-role": "links"}},
			expect: `<ul id="links" class="panel-list custom" data-role="links"></ul>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf strings.Builder
			if err := PanelList(tt.props).Render(context.Background(), &buf); err != nil {
				t.Fatalf("render failed: %v", err)
			}
			got := strings.TrimSpace(buf.String())
			if got != tt.expect {
				t.Errorf("expected:\n%s\ngot:\n%s", tt.expect, got)
			}
		})
	}
}

func TestPanelItems(t *testing.T) {
	tests := []struct {
		name   string
		props  ItemsProps
		expect string
	}{
		{
			name:   "Empty",
			props:  ItemsProps{},
			expect: `<nav class="panel"><ul class="panel-list"></ul></nav>`,
		},
		{
			name: "Heading and links",
			props: ItemsProps{
				Heading: "Tags",
				Links: []Link{
					{Label: "Go", Href: "/tags/go", IsActive: true},
					{Label: "Templ", Href: "/tags/templ"},
				},
			},
			expect: `<nav class="panel">` +
				`<p class="panel-heading">Tags</p>` +
				`<ul class="panel-list">` +
				`<li><a href="/tags/go" aria-current="page">Go</a></li>` +
				`<li><a href="/tags/templ">Templ</a></li>` +
				`</ul></nav>`,
		},
		{
			name: "Link without href",
			props: ItemsProps{
				Links: []Link{{Label: "Plain"}},
			},
			expect: `<nav class="panel"><ul class="panel-list"><li><a>Plain</a></li></ul></nav>`,
		},
		{
			name: "Props pass through to the container",
			props: ItemsProps{
				ID:         "filters",
				Class:      []string{"custom"},
				Color:      IsLink,
				IsWrapped:  true,
				Attributes: templ.Attributes{"data-role": "filters"},
				Links:      []Link{{Label: "All", Href: "/"}},
			},
			expect: `<nav id="filters" class="panel is-link is-wrapped custom" data-role="filters"><ul class="panel-list">` +
				`<li><a href="/">All</a></li>` +
				`</ul></nav>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf strings.Builder
			if err := PanelItems(tt.props).Render(context.Background(), &buf); err != nil {
				t.Fatalf("render failed: %v", err)
			}
			got := collapse(buf.String())
			if got != tt.expect {
				t.Errorf("expected:\n%s\ngot:\n%s", tt.expect, got)
			}
		})
	}
}

// collapse trims the rendered output and removes the whitespace templ leaves
// between conditional nodes, so assertions compare markup only.
func collapse(s string) string {
	for _, pair := range [][2]string{{"> <", "><"}, {">\n<", "><"}, {"\n", ""}} {
		s = strings.ReplaceAll(s, pair[0], pair[1])
	}
	return strings.TrimSpace(s)
}
