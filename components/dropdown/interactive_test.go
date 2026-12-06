package dropdown

import (
	"context"
	"strings"
	"testing"
)

func TestDropdownTriggerInteractive(t *testing.T) {
	tests := []struct {
		name   string
		props  DropdownTriggerProps
		want   []string
		absent []string
	}{
		{
			name:  "toggles target",
			props: DropdownTriggerProps{IsInteractive: true, TargetID: "my-dropdown"},
			want:  []string{"onclick=", `&#34;my-dropdown&#34;`, "setActive", "aria-expanded", "'Escape'", "closest('.dropdown-item')"},
		},
		{
			name:   "interactive without target renders no handler",
			props:  DropdownTriggerProps{IsInteractive: true},
			absent: []string{"onclick="},
		},
		{
			name:   "no handler by default",
			props:  DropdownTriggerProps{},
			absent: []string{"onclick=", "<script>"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var b strings.Builder
			if err := DropdownTrigger(tt.props).Render(context.Background(), &b); err != nil {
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
