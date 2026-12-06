package icon

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/alexferl/templaui/helpers"
)

func TestIcon(t *testing.T) {
	tests := []struct {
		name   string
		props  IconProps
		expect string
	}{
		{
			name:   "Default",
			props:  IconProps{},
			expect: `<span class="icon" aria-hidden="true"></span>`,
		},
		{
			name:   "With ID and custom classes",
			props:  IconProps{ID: "icon1", Class: []string{"custom-icon"}},
			expect: `<span id="icon1" class="icon custom-icon" aria-hidden="true"></span>`,
		},
		{
			name:   "With small size",
			props:  IconProps{Size: IsSmall},
			expect: `<span class="icon is-small" aria-hidden="true"></span>`,
		},
		{
			name:   "With medium size",
			props:  IconProps{Size: IsMedium},
			expect: `<span class="icon is-medium" aria-hidden="true"></span>`,
		},
		{
			name:   "With large size",
			props:  IconProps{Size: IsLarge},
			expect: `<span class="icon is-large" aria-hidden="true"></span>`,
		},
		{
			name:   "With color",
			props:  IconProps{TextColor: helpers.IsPrimary},
			expect: `<span class="icon is-primary" aria-hidden="true"></span>`,
		},
		{
			name:   "With danger color",
			props:  IconProps{TextColor: helpers.IsDanger},
			expect: `<span class="icon is-danger" aria-hidden="true"></span>`,
		},
		{
			name:   "With color and size",
			props:  IconProps{TextColor: helpers.IsSuccess, Size: IsLarge},
			expect: `<span class="icon is-success is-large" aria-hidden="true"></span>`,
		},
		{
			name:   "With accessible label",
			props:  IconProps{AriaLabel: "Home"},
			expect: `<span class="icon" role="img" aria-label="Home"></span>`,
		},
		{
			name: "All fields combined",
			props: IconProps{
				ID:         "main-icon",
				Class:      []string{"foo", "bar"},
				TextColor:  helpers.IsWarning,
				Size:       IsMedium,
				Attributes: templ.Attributes{"aria-hidden": "true"},
			},
			expect: `<span id="main-icon" class="icon is-warning is-medium foo bar" aria-hidden="true"></span>`,
		},
		{
			name:   "With skeleton",
			props:  IconProps{IsSkeleton: true},
			expect: `<span class="icon is-skeleton" aria-hidden="true"></span>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf strings.Builder
			err := Icon(tt.props).Render(context.Background(), &buf)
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

func TestIconText(t *testing.T) {
	tests := []struct {
		name   string
		props  IconTextProps
		expect string
	}{
		{
			name:   "Default",
			props:  IconTextProps{},
			expect: `<span class="icon-text"></span>`,
		},
		{
			name:   "With ID and custom classes",
			props:  IconTextProps{ID: "icontext1", Class: []string{"custom-icontext"}},
			expect: `<span id="icontext1" class="icon-text custom-icontext"></span>`,
		},
		{
			name:   "With size",
			props:  IconTextProps{Size: IsLarge},
			expect: `<span class="icon-text is-large"></span>`,
		},
		{
			name:   "With color",
			props:  IconTextProps{TextColor: helpers.IsInfo},
			expect: `<span class="icon-text is-info"></span>`,
		},
		{
			name:   "With color and size",
			props:  IconTextProps{TextColor: helpers.IsDark, Size: IsSmall},
			expect: `<span class="icon-text is-dark is-small"></span>`,
		},
		{
			name: "All fields combined",
			props: IconTextProps{
				ID:         "text-icon",
				Class:      []string{"inline", "aligned"},
				TextColor:  helpers.IsLink,
				Size:       IsMedium,
				Attributes: templ.Attributes{"data-inline": "true"},
			},
			expect: `<span id="text-icon" class="icon-text is-link is-medium inline aligned" data-inline="true"></span>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf strings.Builder
			err := IconText(tt.props).Render(context.Background(), &buf)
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
