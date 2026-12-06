package modal

import (
	"context"
	"strings"
	"testing"
)

func TestModalInteractive(t *testing.T) {
	tests := []struct {
		name   string
		props  ModalProps
		want   []string
		absent []string
	}{
		{
			name:  "installs modal behavior",
			props: ModalProps{ID: "confirm-modal", IsInteractive: true},
			want:  []string{"<script>", "MutationObserver", "'Escape'", "modal-background", "modal-close"},
		},
		{
			name:   "requires an ID",
			props:  ModalProps{IsInteractive: true},
			absent: []string{"<script>"},
		},
		{
			name:   "no script by default",
			props:  ModalProps{ID: "confirm-modal"},
			absent: []string{"<script>"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var b strings.Builder
			if err := Modal(tt.props).Render(context.Background(), &b); err != nil {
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

func TestModalCloseInteractive(t *testing.T) {
	tests := []struct {
		name   string
		props  ModalCloseProps
		want   []string
		absent []string
	}{
		{
			name:  "removes active from target",
			props: ModalCloseProps{IsInteractive: true, TargetID: "confirm-modal"},
			want:  []string{"onclick=", `&#34;confirm-modal&#34;`, "classList.remove('is-active')"},
		},
		{
			name:   "no handler by default",
			props:  ModalCloseProps{},
			absent: []string{"onclick=", "<script>"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var b strings.Builder
			if err := ModalClose(tt.props).Render(context.Background(), &b); err != nil {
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
