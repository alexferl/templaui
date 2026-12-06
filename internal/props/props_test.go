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

func TestHas(t *testing.T) {
	attrs := templ.Attributes{"aria-label": "Menu"}
	if !Has(attrs, "aria-label") {
		t.Error("Has returned false for a present key")
	}
	if Has(attrs, "role") {
		t.Error("Has returned true for a missing key")
	}
	if Has(nil, "aria-label") {
		t.Error("Has returned true for a nil map")
	}
}

func TestARIAValue(t *testing.T) {
	attrs := templ.Attributes{"aria-label": "custom"}
	tests := []struct {
		name     string
		value    string
		attrs    templ.Attributes
		fallback string
		want     string
	}{
		{"explicit value", "explicit", nil, "fallback", "explicit"},
		{"fallback", "", nil, "fallback", "fallback"},
		{"attribute wins", "", attrs, "fallback", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ARIAValue(tt.value, tt.attrs, "aria-label", tt.fallback); got != tt.want {
				t.Errorf("ARIAValue() = %q, want %q", got, tt.want)
			}
		})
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
