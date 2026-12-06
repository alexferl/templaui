package menu

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func TestMenuItem(t *testing.T) {
	tests := []struct {
		name   string
		props  MenuItemProps
		expect string
	}{
		{
			name:   "Defaults to a div",
			props:  MenuItemProps{},
			expect: `<div class="menu-item"></div>`,
		},
		{
			name:   "Href renders an anchor",
			props:  MenuItemProps{Href: "/dashboard", IsActive: true},
			expect: `<a href="/dashboard" aria-current="page" class="menu-item is-active"></a>`,
		},
		{
			name:   "Kind button",
			props:  MenuItemProps{Kind: ItemKindButton, IsSelected: true},
			expect: `<button type="button" class="menu-item is-selected"></button>`,
		},
		{
			name:   "Kind div wins over href",
			props:  MenuItemProps{Kind: ItemKindDiv, Href: "/ignored", Class: []string{"custom"}},
			expect: `<div class="menu-item custom"></div>`,
		},
		{
			name: "Attributes and ID",
			props: MenuItemProps{
				ID:         "item1",
				Kind:       ItemKindButton,
				Attributes: templ.Attributes{"data-action": "delete"},
			},
			expect: `<button id="item1" type="button" class="menu-item" data-action="delete"></button>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf strings.Builder
			if err := MenuItem(tt.props).Render(context.Background(), &buf); err != nil {
				t.Fatalf("render failed: %v", err)
			}
			got := strings.TrimSpace(buf.String())
			if got != tt.expect {
				t.Errorf("expected:\n%s\ngot:\n%s", tt.expect, got)
			}
		})
	}
}

func TestMenuItems(t *testing.T) {
	tests := []struct {
		name   string
		props  ItemsProps
		expect string
	}{
		{
			name:   "Empty",
			props:  ItemsProps{},
			expect: `<aside class="menu"><ul class="menu-list"></ul></aside>`,
		},
		{
			name: "Links and a button",
			props: ItemsProps{
				Items: []Item{
					{Label: "Dashboard", Href: "/dashboard", IsActive: true},
					{Label: "Settings", Href: "/settings"},
					{Label: "Sign out", IsButton: true},
				},
			},
			expect: `<aside class="menu"><ul class="menu-list">` +
				`<li><a href="/dashboard" aria-current="page" class="menu-item is-active">Dashboard</a></li>` +
				`<li><a href="/settings" class="menu-item">Settings</a></li>` +
				`<li><button type="button" class="menu-item">Sign out</button></li>` +
				`</ul></aside>`,
		},
		{
			name: "IsButton renders a button for click-driven items",
			props: ItemsProps{
				Items: []Item{
					{Label: "Sign out", IsButton: true},
					{Label: "Plain"},
				},
			},
			expect: `<aside class="menu"><ul class="menu-list">` +
				`<li><button type="button" class="menu-item">Sign out</button></li>` +
				`<li><div class="menu-item">Plain</div></li>` +
				`</ul></aside>`,
		},
		{
			name: "Nested children render a sub-list",
			props: ItemsProps{
				Items: []Item{
					{Label: "Settings", Href: "/settings", Children: []Item{
						{Label: "Profile", Href: "/settings/profile"},
						{Label: "Billing", Href: "/settings/billing", IsActive: true},
					}},
				},
			},
			expect: `<aside class="menu"><ul class="menu-list">` +
				`<li><a href="/settings" class="menu-item">Settings</a><ul>` +
				`<li><a href="/settings/profile" class="menu-item">Profile</a></li>` +
				`<li><a href="/settings/billing" aria-current="page" class="menu-item is-active">Billing</a></li>` +
				`</ul></li>` +
				`</ul></aside>`,
		},
		{
			name: "Props pass through to the container",
			props: ItemsProps{
				ID:         "side",
				Class:      []string{"custom"},
				AriaLabel:  "Sections",
				Size:       IsLarge,
				IsActive:   true,
				Attributes: templ.Attributes{"data-role": "nav"},
				Items:      []Item{{Label: "Home", Href: "/"}},
			},
			expect: `<aside id="side" class="menu is-large is-active custom" aria-label="Sections" data-role="nav"><ul class="menu-list">` +
				`<li><a href="/" class="menu-item">Home</a></li>` +
				`</ul></aside>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf strings.Builder
			if err := MenuItems(tt.props).Render(context.Background(), &buf); err != nil {
				t.Fatalf("render failed: %v", err)
			}
			got := strings.TrimSpace(buf.String())
			if got != tt.expect {
				t.Errorf("expected:\n%s\ngot:\n%s", tt.expect, got)
			}
		})
	}
}
