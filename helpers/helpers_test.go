package helpers

import "testing"

func TestHelperValues(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  string
	}{
		{"is-relative", string(IsRelative), "is-relative"},
		{"is-skeleton", string(IsSkeleton), "is-skeleton"},
		{"has-skeleton", string(HasSkeleton), "has-skeleton"},
		{"is-palette-primary", string(IsPalettePrimary), "is-palette-primary"},
		{"is-palette-danger", string(IsPaletteDanger), "is-palette-danger"},
		{"is-palette-white", string(IsPaletteWhite), "is-palette-white"},
		{"has-spaced-navbar-fixed-top", string(HasSpacedNavbarFixedTop), "has-spaced-navbar-fixed-top"},
		{"has-spaced-navbar-fixed-bottom", string(HasSpacedNavbarFixedBottom), "has-spaced-navbar-fixed-bottom"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.value != tt.want {
				t.Errorf("expected %q, got %q", tt.want, tt.value)
			}
		})
	}
}

func TestPaletteValues(t *testing.T) {
	palettes := []Palette{
		IsPaletteBlack,
		IsPaletteDanger,
		IsPaletteDark,
		IsPaletteInfo,
		IsPaletteLight,
		IsPaletteLink,
		IsPalettePrimary,
		IsPaletteSuccess,
		IsPaletteText,
		IsPaletteWarning,
		IsPaletteWhite,
	}

	seen := make(map[Palette]bool, len(palettes))
	for _, p := range palettes {
		if seen[p] {
			t.Errorf("duplicate palette value: %q", p)
		}
		seen[p] = true
		if p == "" {
			t.Error("palette value must not be empty")
		}
	}
}
