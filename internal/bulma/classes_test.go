package bulma

import (
	"reflect"
	"testing"
)

func TestParseClasses(t *testing.T) {
	css := `
/*! bulma.io v1.0.4 | MIT License */
.button, .is-primary.input { color: red; }
/* .fake { color: blue; } */
@media (min-width: 769px) {
  .columns.is-centered { margin: 0; }
  .is-gap-0\.5 { gap: 0; }
}
@keyframes slide {
  from { opacity: 0; }
  50% { opacity: .5; }
  to { opacity: 1; }
}
[href$=".pdf"] { color: blue; }
[data-x="a\"b"] .quoted { color: red; }
.has-text-danger:hover { color: red; }
.box::after { content: "/* not a comment */ .nope"; }
`

	want := map[string]struct{}{
		"button":          {},
		"is-primary":      {},
		"input":           {},
		"columns":         {},
		"is-centered":     {},
		"is-gap-0.5":      {},
		"has-text-danger": {},
		"box":             {},
		"quoted":          {},
	}
	got := ParseClasses(css)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ParseClasses() = %v, want %v", got, want)
	}
}

func TestParseClassesUnterminatedComment(t *testing.T) {
	got := ParseClasses(`.before {} /* unterminated`)
	if _, ok := got["before"]; !ok {
		t.Errorf("ParseClasses() = %v, want class before the comment", got)
	}
}

func TestStripCommentsPreservesStrings(t *testing.T) {
	in := `a { background: url("/*keep*/"); } /* drop */`
	want := `a { background: url("/*keep*/"); } `
	if got := stripComments(in); got != want {
		t.Errorf("stripComments() = %q, want %q", got, want)
	}
}
