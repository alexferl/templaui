package props

import "testing"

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
