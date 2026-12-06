package props

import (
	"testing"

	"github.com/a-h/templ"
)

func TestFirst(t *testing.T) {
	type p struct{ ID string }

	if got := First[p](); got != (p{}) {
		t.Errorf("First with no values: got %+v, want zero", got)
	}
	if got := First(p{ID: "a"}, p{ID: "b"}); got.ID != "a" {
		t.Errorf("First with values: got %+v, want first", got)
	}
}

func TestSome(t *testing.T) {
	if got := Some(3); got == nil || *got != 3 {
		t.Errorf("Some(3) = %v, want pointer to 3", got)
	}
	if got := Some(""); got == nil || *got != "" {
		t.Errorf("Some(\"\") = %v, want pointer to empty string", got)
	}
}

type Size string

const IsLarge Size = "is-large"

func TestClassList(t *testing.T) {
	tests := []struct {
		name string
		list ClassList
		want string
	}{
		{"zero value", ClassList{}, ""},
		{"new class", NewClass("button"), "button"},
		{"add enabled", NewClass("button").Add("is-primary", true), "button is-primary"},
		{"add disabled", NewClass("button").Add("is-primary", false), "button"},
		{"add empty", NewClass("button").Add("", true), "button"},
		{"add bulma type", NewClass("button").Add(IsLarge, true), "button is-large"},
		{"add all", NewClass("button").AddAll([]string{"foo", "bar"}), "button foo bar"},
		{"chained", NewClass("button").Add(IsLarge, true).Add("is-loading", false).AddAll([]string{"x"}).Add("is-skeleton", true), "button is-large x is-skeleton"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.list.CSS().String(); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// TestClassListRendersThroughTempl ensures the class list survives templ's
// class resolver, which is what makes the helper safe to use in .templ files.
// Generated code resolves the class attribute by passing every item through
// templ.CSSClasses, which supports strings, templ.KV, and ~string types.
func TestClassListRendersThroughTempl(t *testing.T) {
	class := NewClass("button").Add(IsLarge, true).AddAll([]string{"foo"}).CSS()
	if got := templ.CSSClasses(class).String(); got != "button is-large foo" {
		t.Errorf("got %q, want %q", got, "button is-large foo")
	}
}
