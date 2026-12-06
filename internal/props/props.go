// Package props provides small generic helpers shared by templaui
// components.
//
// Every component in this library accepts optional properties through a
// variadic parameter, e.g. Button(props ...ButtonProps). Components use
// First to obtain the provided properties or a usable zero value.
//
// Class attributes are built with the style package instead, which renders
// a plain string without templ's CSS class resolver:
//
//	class={ style.New("button").Add(p.Size, p.Size != "").AddAll(p.Class).String() }
package props

import "github.com/a-h/templ"

// First returns the first element of vals, or the zero value of T when
// vals is empty.
//
// Components call it from their rendering prologue:
//
//	{{ p := propsutil.First(props...) }}
func First[T any](vals ...T) T {
	var zero T
	if len(vals) > 0 {
		return vals[0]
	}
	return zero
}

// Some returns a pointer to a copy of v.
//
// It exists for optional scalar properties such as Progress. Value, where
// nil means "no value" and must be distinguishable from a zero value.
func Some[T any](v T) *T {
	return new(v)
}

// Has reports whether attrs contains key.
//
// Components use it to avoid emitting an accessibility attribute twice when
// the caller already supplied one through Attributes.
func Has(attrs templ.Attributes, key string) bool {
	_, ok := attrs[key]
	return ok
}

// ARIAValue returns the value to emit for an accessibility attribute.
//
// value wins when set; otherwise fallback is used unless attrs already
// contains key, in which case ARIAValue returns "" so no duplicate
// attribute is rendered.
func ARIAValue(value string, attrs templ.Attributes, key, fallback string) string {
	if value != "" {
		return value
	}
	if Has(attrs, key) {
		return ""
	}
	return fallback
}
