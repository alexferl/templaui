package input

import (
	"context"
	"strings"
	"testing"
)

// TestInputPattern covers the pattern attribute, which the existing table
// does not exercise.
func TestInputPattern(t *testing.T) {
	var buf strings.Builder
	props := InputProps{Pattern: "[0-9]{3}", Min: "1", Max: "9", Step: "1", Autocomplete: "off"}
	if err := Input(props).Render(context.Background(), &buf); err != nil {
		t.Fatalf("render failed: %v", err)
	}
	got := buf.String()
	for _, want := range []string{`pattern="[0-9]{3}"`, `min="1"`, `max="9"`, `step="1"`, `autocomplete="off"`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}
}
