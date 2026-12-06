package span

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func TestSpan(t *testing.T) {
	tests := []struct {
		name   string
		props  SpanProps
		expect string
	}{
		{
			name:   "Default",
			props:  SpanProps{},
			expect: `<span></span>`,
		},
		{
			name:   "With ID and classes",
			props:  SpanProps{ID: "s1", Class: []string{"has-text-primary", "is-italic"}},
			expect: `<span id="s1" class="has-text-primary is-italic"></span>`,
		},
		{
			name:   "With attributes",
			props:  SpanProps{Attributes: templ.Attributes{"data-value": "42"}},
			expect: `<span data-value="42"></span>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf strings.Builder
			if err := Span(tt.props).Render(context.Background(), &buf); err != nil {
				t.Fatalf("render failed: %v", err)
			}
			got := strings.TrimSpace(buf.String())
			if got != tt.expect {
				t.Errorf("expected:\n%s\ngot:\n%s", tt.expect, got)
			}
		})
	}
}
