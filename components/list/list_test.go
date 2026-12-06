package list

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// normalize collapses the insignificant whitespace templ emits between
// sibling elements so expectations stay readable.
func normalize(s string) string {
	s = strings.TrimSpace(s)
	for strings.Contains(s, "> <") {
		s = strings.ReplaceAll(s, "> <", "><")
	}
	return s
}

func render(t *testing.T, c templ.Component) string {
	t.Helper()
	var buf strings.Builder
	if err := c.Render(context.Background(), &buf); err != nil {
		t.Fatalf("render failed: %v", err)
	}
	return normalize(buf.String())
}

func TestList(t *testing.T) {
	tests := []struct {
		name   string
		list   templ.Component
		expect string
	}{
		{
			name:   "String items",
			list:   List(ListProps[string]{Items: []string{"a", "b"}}),
			expect: `<ul><li>a</li><li>b</li></ul>`,
		},
		{
			name:   "Int items ordered",
			list:   List(ListProps[int]{Items: []int{1, 2}, IsOrdered: true}),
			expect: `<ol><li>1</li><li>2</li></ol>`,
		},
		{
			name: "Custom renderer",
			list: List(ListProps[string]{
				Items: []string{"x"},
				Render: func(s string) templ.Component {
					return templ.Raw("<i>" + s + "</i>")
				},
			}),
			expect: `<ul><li><i>x</i></li></ul>`,
		},
		{
			name: "With ID, classes and attributes",
			list: List(ListProps[string]{
				ID:         "l1",
				Class:      []string{"foo", "bar"},
				Items:      []string{"a"},
				Attributes: templ.Attributes{"data-x": "y"},
			}),
			expect: `<ul id="l1" class="foo bar" data-x="y"><li>a</li></ul>`,
		},
		{
			name:   "Zero props",
			list:   List[string](),
			expect: `<ul></ul>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := render(t, tt.list); got != tt.expect {
				t.Errorf("expected:\n%s\ngot:\n%s", tt.expect, got)
			}
		})
	}
}

func TestListItem(t *testing.T) {
	var buf strings.Builder
	err := ListItem(ListItemProps{ID: "i1", Class: []string{"foo"}, Attributes: templ.Attributes{"data-x": "y"}}).
		Render(templ.WithChildren(context.Background(), templ.Raw("text")), &buf)
	if err != nil {
		t.Fatalf("render failed: %v", err)
	}
	got := normalize(buf.String())
	want := `<li id="i1" class="foo" data-x="y">text</li>`
	if got != want {
		t.Errorf("expected:\n%s\ngot:\n%s", want, got)
	}
}
