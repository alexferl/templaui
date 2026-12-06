package dropdown

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func TestDropdownButton(t *testing.T) {
	tests := []struct {
		name   string
		props  DropdownButtonProps
		expect string
	}{
		{
			name:   "Default",
			props:  DropdownButtonProps{},
			expect: `<button type="button" class="button" aria-haspopup="true" aria-expanded="false"></button>`,
		},
		{
			name:   "With target",
			props:  DropdownButtonProps{TargetID: "actions"},
			expect: `<button type="button" class="button" aria-haspopup="true" aria-controls="actions" aria-expanded="false"></button>`,
		},
		{
			name:   "With active state",
			props:  DropdownButtonProps{TargetID: "actions", IsActive: true},
			expect: `<button type="button" class="button" aria-haspopup="true" aria-controls="actions" aria-expanded="true"></button>`,
		},
		{
			name:   "With ID, type and accessible label",
			props:  DropdownButtonProps{ID: "trigger", Type: "submit", Class: []string{"is-primary"}, AriaLabel: "Actions"},
			expect: `<button id="trigger" type="submit" class="button is-primary" aria-label="Actions" aria-haspopup="true" aria-expanded="false"></button>`,
		},
		{
			name:   "Attributes override aria state",
			props:  DropdownButtonProps{IsActive: true, Attributes: templ.Attributes{"aria-expanded": "true"}},
			expect: `<button type="button" class="button" aria-haspopup="true" aria-expanded="true"></button>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var b strings.Builder
			if err := DropdownButton(tt.props).Render(context.Background(), &b); err != nil {
				t.Fatalf("render failed: %v", err)
			}
			if got := strings.TrimSpace(b.String()); got != tt.expect {
				t.Errorf("expected:\n%s\ngot:\n%s", tt.expect, got)
			}
		})
	}
}
