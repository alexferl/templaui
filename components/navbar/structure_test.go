package navbar

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func TestNavbarTabs(t *testing.T) {
	tests := []struct {
		name   string
		props  NavbarTabsProps
		expect string
	}{
		{
			name:   "Default",
			props:  NavbarTabsProps{},
			expect: `<div class="navbar-tabs"></div>`,
		},
		{
			name:   "With ID, classes and attributes",
			props:  NavbarTabsProps{ID: "tabs", Class: []string{"custom"}, Attributes: templ.Attributes{"data-role": "tabs"}},
			expect: `<div id="tabs" class="navbar-tabs custom" data-role="tabs"></div>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf strings.Builder
			if err := NavbarTabs(tt.props).Render(context.Background(), &buf); err != nil {
				t.Fatalf("render failed: %v", err)
			}
			got := strings.TrimSpace(buf.String())
			if got != tt.expect {
				t.Errorf("expected:\n%s\ngot:\n%s", tt.expect, got)
			}
		})
	}
}

func TestNavbarContent(t *testing.T) {
	tests := []struct {
		name   string
		props  NavbarContentProps
		expect string
	}{
		{
			name:   "Default",
			props:  NavbarContentProps{},
			expect: `<div class="navbar-content"></div>`,
		},
		{
			name:   "With ID, classes and attributes",
			props:  NavbarContentProps{ID: "content", Class: []string{"custom"}, Attributes: templ.Attributes{"data-role": "content"}},
			expect: `<div id="content" class="navbar-content custom" data-role="content"></div>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf strings.Builder
			if err := NavbarContent(tt.props).Render(context.Background(), &buf); err != nil {
				t.Fatalf("render failed: %v", err)
			}
			got := strings.TrimSpace(buf.String())
			if got != tt.expect {
				t.Errorf("expected:\n%s\ngot:\n%s", tt.expect, got)
			}
		})
	}
}

func TestNavbarBurgerKeyboardReachable(t *testing.T) {
	// The burger is an anchor with role="button". Without tabindex it is
	// unreachable with the keyboard, so a custom tabindex must win but the
	// default must be present.
	var buf strings.Builder
	if err := NavbarBurger(NavbarBurgerProps{
		Attributes: templ.Attributes{"tabindex": "-1"},
	}).Render(context.Background(), &buf); err != nil {
		t.Fatalf("render failed: %v", err)
	}
	got := buf.String()
	if !strings.Contains(got, `tabindex="-1"`) {
		t.Errorf("explicit tabindex was not preserved:\n%s", got)
	}
	if strings.Contains(got, `tabindex="0"`) {
		t.Errorf("tabindex was emitted twice:\n%s", got)
	}
}
