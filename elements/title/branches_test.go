package title

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// TestTitleIDPerLevel covers the ID attribute on each heading level; templ
// generates separate code for every h1-h6 branch.
func TestTitleIDPerLevel(t *testing.T) {
	for level := 1; level <= 6; level++ {
		t.Run(string(rune('0'+level)), func(t *testing.T) {
			var buf strings.Builder
			if err := Title(TitleProps{Level: level, ID: "t"}).Render(context.Background(), &buf); err != nil {
				t.Fatalf("render failed: %v", err)
			}
			want := "<h" + string(rune('0'+level)) + ` id="t" class="title"></h` + string(rune('0'+level)) + ">"
			if got := strings.TrimSpace(buf.String()); got != want {
				t.Errorf("expected:\n%s\ngot:\n%s", want, got)
			}
		})
	}
}

func TestSubtitleIDPerLevel(t *testing.T) {
	for level := 1; level <= 6; level++ {
		t.Run(string(rune('0'+level)), func(t *testing.T) {
			var buf strings.Builder
			if err := Subtitle(SubtitleProps{Level: level, ID: "s"}).Render(context.Background(), &buf); err != nil {
				t.Fatalf("render failed: %v", err)
			}
			want := "<h" + string(rune('0'+level)) + ` id="s" class="subtitle"></h` + string(rune('0'+level)) + ">"
			if got := strings.TrimSpace(buf.String()); got != want {
				t.Errorf("expected:\n%s\ngot:\n%s", want, got)
			}
		})
	}
}

// TestTitleChildrenAndAttributes covers the children and attributes paths
// that the size/level tables don't exercise.
func TestTitleChildrenAndAttributes(t *testing.T) {
	var buf strings.Builder
	ctx := templ.WithChildren(context.Background(), templ.Raw("hi"))
	props := TitleProps{Attributes: templ.Attributes{"data-x": "y"}}
	if err := Title(props).Render(ctx, &buf); err != nil {
		t.Fatalf("render failed: %v", err)
	}
	got := strings.TrimSpace(buf.String())
	if !strings.Contains(got, `data-x="y"`) || !strings.Contains(got, "hi") {
		t.Errorf("unexpected output: %s", got)
	}
}
