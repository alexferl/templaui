package selectfield

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// TestOptionBranches covers the ID, the class join, children and the
// attribute spread, none of which the value/selected/disabled table touches.
func TestOptionBranches(t *testing.T) {
	var buf strings.Builder
	props := OptionProps{
		ID:         "o1",
		Value:      "v",
		Class:      []string{"x", "y"},
		Attributes: templ.Attributes{"data-k": "v"},
	}
	ctx := templ.WithChildren(context.Background(), templ.Raw("Text"))
	if err := Option(props).Render(ctx, &buf); err != nil {
		t.Fatalf("render failed: %v", err)
	}
	got := strings.TrimSpace(buf.String())
	want := `<option id="o1" value="v" class="x y" data-k="v">Text</option>`
	if got != want {
		t.Errorf("expected:\n%s\ngot:\n%s", want, got)
	}
}

// TestOptgroupBranches covers the ID, the class join, children and the
// attribute spread.
func TestOptgroupBranches(t *testing.T) {
	var buf strings.Builder
	props := OptgroupProps{
		ID:         "g1",
		Label:      "Group",
		Class:      []string{"x"},
		Attributes: templ.Attributes{"data-k": "v"},
	}
	ctx := templ.WithChildren(context.Background(), templ.Raw("<option>a</option>"))
	if err := Optgroup(props).Render(ctx, &buf); err != nil {
		t.Fatalf("render failed: %v", err)
	}
	got := strings.TrimSpace(buf.String())
	want := `<optgroup id="g1" label="Group" class="x" data-k="v"><option>a</option></optgroup>`
	if got != want {
		t.Errorf("expected:\n%s\ngot:\n%s", want, got)
	}
}
