package skeleton

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func TestBlock(t *testing.T) {
	tests := []struct {
		name   string
		props  BlockProps
		expect string
	}{
		{
			name:   "Default",
			props:  BlockProps{},
			expect: `<div class="skeleton-block" aria-hidden="true"></div>`,
		},
		{
			name:   "With ID and custom classes",
			props:  BlockProps{ID: "block1", Class: []string{"foo", "bar"}},
			expect: `<div id="block1" class="skeleton-block foo bar" aria-hidden="true"></div>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf strings.Builder
			err := Block(tt.props).Render(context.Background(), &buf)
			if err != nil {
				t.Fatalf("render failed: %v", err)
			}
			got := strings.TrimSpace(buf.String())
			if got != tt.expect {
				t.Errorf("expected:\n%s\ngot:\n%s", tt.expect, got)
			}
		})
	}
}

func TestLines(t *testing.T) {
	emptyLine := "<div></div>"
	tests := []struct {
		name   string
		props  LinesProps
		expect string
	}{
		{
			name:   "Default five lines",
			props:  LinesProps{},
			expect: `<div class="skeleton-lines" aria-hidden="true">` + strings.Repeat(emptyLine, 5) + `</div>`,
		},
		{
			name:   "Custom line count",
			props:  LinesProps{Count: 3},
			expect: `<div class="skeleton-lines" aria-hidden="true">` + strings.Repeat(emptyLine, 3) + `</div>`,
		},
		{
			name:   "Non-positive count falls back to default",
			props:  LinesProps{Count: -1},
			expect: `<div class="skeleton-lines" aria-hidden="true">` + strings.Repeat(emptyLine, 5) + `</div>`,
		},
		{
			name:   "With ID and custom classes",
			props:  LinesProps{ID: "lines1", Class: []string{"foo"}, Count: 2},
			expect: `<div id="lines1" class="skeleton-lines foo" aria-hidden="true">` + strings.Repeat(emptyLine, 2) + `</div>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf strings.Builder
			err := Lines(tt.props).Render(context.Background(), &buf)
			if err != nil {
				t.Fatalf("render failed: %v", err)
			}
			got := strings.TrimSpace(buf.String())
			if got != tt.expect {
				t.Errorf("expected:\n%s\ngot:\n%s", tt.expect, got)
			}
		})
	}
}

func TestBlockChildren(t *testing.T) {
	var buf strings.Builder
	err := Block().Render(context.Background(), &buf)
	if err != nil {
		t.Fatalf("render failed: %v", err)
	}
	if got := strings.TrimSpace(buf.String()); got != `<div class="skeleton-block" aria-hidden="true"></div>` {
		t.Errorf("unexpected output: %s", got)
	}
}

func TestAttributes(t *testing.T) {
	var buf strings.Builder
	err := Block(BlockProps{Attributes: templ.Attributes{"data-testid": "loader"}}).Render(context.Background(), &buf)
	if err != nil {
		t.Fatalf("render failed: %v", err)
	}
	if !strings.Contains(buf.String(), `data-testid="loader"`) {
		t.Errorf("missing data attribute in: %s", buf.String())
	}
	if !strings.Contains(buf.String(), `aria-hidden="true"`) {
		t.Errorf("missing default aria-hidden in: %s", buf.String())
	}
}

func TestAriaHiddenOverride(t *testing.T) {
	var buf strings.Builder
	err := Block(BlockProps{Attributes: templ.Attributes{"aria-hidden": "false"}}).Render(context.Background(), &buf)
	if err != nil {
		t.Fatalf("render failed: %v", err)
	}
	got := buf.String()
	if !strings.Contains(got, `aria-hidden="false"`) {
		t.Errorf("missing caller aria-hidden in: %s", got)
	}
	if strings.Count(got, "aria-hidden=") != 1 {
		t.Errorf("duplicate aria-hidden in: %s", got)
	}
}
