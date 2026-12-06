package navbar

import (
	"context"
	"strings"
	"testing"
)

func TestNavbarBurgerInteractive(t *testing.T) {
	tests := []struct {
		name   string
		props  NavbarBurgerProps
		want   []string
		absent []string
	}{
		{
			name:  "defaults to navbar-menu",
			props: NavbarBurgerProps{IsInteractive: true},
			want:  []string{"onclick=", `&#34;navbar-menu&#34;`, "is-active", "'Escape'", "closest('.navbar-item')"},
		},
		{
			name:  "custom target",
			props: NavbarBurgerProps{IsInteractive: true, TargetID: "main-menu"},
			want:  []string{`&#34;main-menu&#34;`},
		},
		{
			name:   "no handler by default",
			props:  NavbarBurgerProps{},
			absent: []string{"onclick=", "<script>"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var b strings.Builder
			if err := NavbarBurger(tt.props).Render(context.Background(), &b); err != nil {
				t.Fatalf("render failed: %v", err)
			}
			got := b.String()
			for _, want := range tt.want {
				if !strings.Contains(got, want) {
					t.Errorf("missing %q in:\n%s", want, got)
				}
			}
			for _, absent := range tt.absent {
				if strings.Contains(got, absent) {
					t.Errorf("unexpected %q in:\n%s", absent, got)
				}
			}
		})
	}
}
