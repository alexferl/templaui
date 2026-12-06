package list

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// TestListOrderedWithIDAndClass covers the ordered branch with ID, class and
// attributes, plus the render path that the unordered tests don't reach.
func TestListOrderedWithIDAndClass(t *testing.T) {
	var buf strings.Builder
	props := ListProps[int]{
		ID:         "o1",
		Class:      []string{"a", "b"},
		Items:      []int{1},
		IsOrdered:  true,
		Attributes: templ.Attributes{"data-k": "v"},
	}
	if err := List(props).Render(context.Background(), &buf); err != nil {
		t.Fatalf("render failed: %v", err)
	}
	got := normalize(buf.String())
	want := `<ol id="o1" class="a b" data-k="v"><li>1</li></ol>`
	if got != want {
		t.Errorf("expected:\n%s\ngot:\n%s", want, got)
	}
}

// TestListRenderComponenttWithID covers the ordered branch when a custom
// renderer is supplied.
func TestListRenderWithID(t *testing.T) {
	var buf strings.Builder
	props := ListProps[string]{
		ID:        "o2",
		Items:     []string{"x"},
		IsOrdered: true,
		Render: func(s string) templ.Component {
			return templ.Raw("<b>" + s + "</b>")
		},
	}
	if err := List(props).Render(context.Background(), &buf); err != nil {
		t.Fatalf("render failed: %v", err)
	}
	got := normalize(buf.String())
	want := `<ol id="o2"><li><b>x</b></li></ol>`
	if got != want {
		t.Errorf("expected:\n%s\ngot:\n%s", want, got)
	}
}
