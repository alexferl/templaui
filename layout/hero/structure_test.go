package hero

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func TestVideo(t *testing.T) {
	tests := []struct {
		name   string
		props  VideoProps
		expect string
	}{
		{
			name:   "Default",
			props:  VideoProps{},
			expect: `<div class="hero-video"></div>`,
		},
		{
			name:   "Transparent",
			props:  VideoProps{IsTransparent: true},
			expect: `<div class="hero-video is-transparent"></div>`,
		},
		{
			name:   "With ID, classes and attributes",
			props:  VideoProps{ID: "bg", Class: []string{"custom"}, Attributes: templ.Attributes{"data-role": "video"}},
			expect: `<div id="bg" class="hero-video custom" data-role="video"></div>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf strings.Builder
			if err := Video(tt.props).Render(context.Background(), &buf); err != nil {
				t.Fatalf("render failed: %v", err)
			}
			got := strings.TrimSpace(buf.String())
			if got != tt.expect {
				t.Errorf("expected:\n%s\ngot:\n%s", tt.expect, got)
			}
		})
	}
}

func TestButtons(t *testing.T) {
	tests := []struct {
		name   string
		props  ButtonsProps
		expect string
	}{
		{
			name:   "Default",
			props:  ButtonsProps{},
			expect: `<div class="hero-buttons"></div>`,
		},
		{
			name:   "With ID, classes and attributes",
			props:  ButtonsProps{ID: "actions", Class: []string{"custom"}, Attributes: templ.Attributes{"data-role": "cta"}},
			expect: `<div id="actions" class="hero-buttons custom" data-role="cta"></div>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf strings.Builder
			if err := Buttons(tt.props).Render(context.Background(), &buf); err != nil {
				t.Fatalf("render failed: %v", err)
			}
			got := strings.TrimSpace(buf.String())
			if got != tt.expect {
				t.Errorf("expected:\n%s\ngot:\n%s", tt.expect, got)
			}
		})
	}
}
