package button

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// TestButtonIDPerElement covers the ID attribute on each of the three
// element branches (input, anchor, button); templ generates separate code.
func TestButtonIDPerElement(t *testing.T) {
	tests := []struct {
		name   string
		props  ButtonProps
		expect string
	}{
		{"button", ButtonProps{ID: "b"}, `<button id="b" type="button" class="button"></button>`},
		{"anchor", ButtonProps{ID: "a", Kind: KindAnchor}, `<a id="a" class="button"></a>`},
		{"input", ButtonProps{ID: "i", Kind: KindInput}, `<input id="i" type="button" class="button">`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf strings.Builder
			if err := Button(tt.props).Render(context.Background(), &buf); err != nil {
				t.Fatalf("render failed: %v", err)
			}
			if got := strings.TrimSpace(buf.String()); got != tt.expect {
				t.Errorf("expected:\n%s\ngot:\n%s", tt.expect, got)
			}
		})
	}
}

// TestButtonChildrenAndAttributes covers content rendering on the anchor and
// button branches and the attribute spread.
func TestButtonChildrenAndAttributes(t *testing.T) {
	for _, tt := range []struct {
		name  string
		props ButtonProps
	}{
		{"button", ButtonProps{}},
		{"anchor", ButtonProps{Kind: KindAnchor}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var buf strings.Builder
			ctx := templ.WithChildren(context.Background(), templ.Raw("Save"))
			tt.props.Attributes = templ.Attributes{"data-x": "y"}
			if err := Button(tt.props).Render(ctx, &buf); err != nil {
				t.Fatalf("render failed: %v", err)
			}
			got := strings.TrimSpace(buf.String())
			if !strings.Contains(got, `data-x="y"`) || !strings.Contains(got, "Save") {
				t.Errorf("unexpected output: %s", got)
			}
		})
	}
}
