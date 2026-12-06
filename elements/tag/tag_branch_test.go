package tag

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// TestTagIDPerElement ensures the ID attribute renders on each of the three
// element branches; templ generates separate code for each, so each needs its
// own case.
func TestTagIDPerElement(t *testing.T) {
	tests := []struct {
		name   string
		props  TagProps
		expect string
	}{
		{"span", TagProps{ID: "s1"}, `<span id="s1" class="tag"></span>`},
		{"anchor", TagProps{ID: "a1", Kind: KindAnchor}, `<a id="a1" class="tag"></a>`},
		{"button", TagProps{ID: "b1", Kind: KindButton}, `<button id="b1" class="tag"></button>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf strings.Builder
			if err := Tag(tt.props).Render(context.Background(), &buf); err != nil {
				t.Fatalf("render failed: %v", err)
			}
			if got := strings.TrimSpace(buf.String()); got != tt.expect {
				t.Errorf("expected:\n%s\ngot:\n%s", tt.expect, got)
			}
		})
	}
}

// TestTagLightColorPerElement covers the is-light shortcut branch that each
// element type has for the light color, plus custom classes and attributes.
func TestTagLightColorPerElement(t *testing.T) {
	tests := []struct {
		name   string
		props  TagProps
		expect string
	}{
		{
			name:   "span light",
			props:  TagProps{Color: IsLight, Class: []string{"x"}, Attributes: templ.Attributes{"data-a": "1"}},
			expect: `<span class="tag is-light x" data-a="1"></span>`,
		},
		{
			name:   "anchor light",
			props:  TagProps{Color: IsLight, Kind: KindAnchor, Size: IsMedium, IsDelete: true},
			expect: `<a class="tag is-medium is-light is-delete"></a>`,
		},
		{
			name:   "button light",
			props:  TagProps{Color: IsLight, Kind: KindButton, IsRounded: true, IsHoverable: true},
			expect: `<button class="tag is-light is-rounded is-hoverable"></button>`,
		},
		{
			name:   "button delete without content",
			props:  TagProps{Kind: KindButton, IsDelete: true},
			expect: `<button class="tag is-delete"></button>`,
		},
		{
			name:   "anchor delete without content",
			props:  TagProps{Kind: KindAnchor, IsDelete: true},
			expect: `<a class="tag is-delete"></a>`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf strings.Builder
			if err := Tag(tt.props).Render(context.Background(), &buf); err != nil {
				t.Fatalf("render failed: %v", err)
			}
			if got := strings.TrimSpace(buf.String()); got != tt.expect {
				t.Errorf("expected:\n%s\ngot:\n%s", tt.expect, got)
			}
		})
	}
}

// TestTagDeleteAriaLabelPerElement covers the default and custom delete
// aria-labels on the anchor and button branches.
func TestTagDeleteAriaLabelPerElement(t *testing.T) {
	tests := []struct {
		name   string
		props  TagProps
		expect string
	}{
		{
			name:   "button default aria",
			props:  TagProps{Kind: KindButton, HasDelete: true},
			expect: `<button class="tag"><button class="delete is-small" aria-label="Remove tag"></button></button>`,
		},
		{
			name:   "button custom aria",
			props:  TagProps{Kind: KindButton, HasDelete: true, DeleteAriaLabel: "Remove button"},
			expect: `<button class="tag"><button class="delete is-small" aria-label="Remove button"></button></button>`,
		},
		{
			name:   "anchor default aria",
			props:  TagProps{Kind: KindAnchor, HasDelete: true},
			expect: `<a class="tag"><button class="delete is-small" aria-label="Remove tag"></button></a>`,
		},
		{
			name:   "anchor custom aria",
			props:  TagProps{Kind: KindAnchor, HasDelete: true, DeleteAriaLabel: "Remove link"},
			expect: `<a class="tag"><button class="delete is-small" aria-label="Remove link"></button></a>`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf strings.Builder
			if err := Tag(tt.props).Render(context.Background(), &buf); err != nil {
				t.Fatalf("render failed: %v", err)
			}
			if got := strings.TrimSpace(buf.String()); got != tt.expect {
				t.Errorf("expected:\n%s\ngot:\n%s", tt.expect, got)
			}
		})
	}
}
