package file

import (
	"context"
	"strings"
	"testing"
)

func TestFileInteractive(t *testing.T) {
	tests := []struct {
		name   string
		props  FileProps
		want   []string
		absent []string
	}{
		{
			name:  "mirrors file names",
			props: FileProps{ID: "upload", HasName: true, IsInteractive: true, TargetID: "upload-name"},
			want:  []string{"<script>", `"upload"`, `"upload-name"`, "input.files"},
		},
		{
			name:   "no script by default",
			props:  FileProps{ID: "upload", HasName: true},
			absent: []string{"<script>"},
		},
		{
			name:   "interactive without target renders no script",
			props:  FileProps{ID: "upload", IsInteractive: true},
			absent: []string{"<script>"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var b strings.Builder
			if err := File(tt.props).Render(context.Background(), &b); err != nil {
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
