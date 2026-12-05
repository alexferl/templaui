// Package props provides small generic helpers shared by templaui
// components.
//
// Every component in this library accepts optional properties through a
// variadic parameter, e.g. Button(props ...ButtonProps). Components use
// First to obtain the provided properties or a usable zero value, and
// ClassList to build the class attribute without manual string joins.
package props

import "github.com/a-h/templ"

// First returns the first element of vals, or the zero value of T when
// vals is empty.
//
// Components call it from their rendering prologue:
//
//	{{ p := props.First(props...) }}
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

// ClassList builds a Bulma class attribute.
//
// It wraps templ.CSSClasses so the templ runtime resolves every entry:
// strings, templ.KV conditionals, and Bulma class name types such as
// button.Color or title.Size, without callers converting them to string
// first. The zero value is ready to use.
//
//	class={ props.NewClass("button").
//		Add(p.Size, p.Size != "").
//		Add("is-loading", p.IsLoading).
//		AddAll(p.Class).
//		CSS() }
type ClassList []any

// NewClass starts a class list with the given unconditional class names.
func NewClass(classes ...string) ClassList {
	c := make(ClassList, 0, len(classes))
	for _, class := range classes {
		c = append(c, class)
	}
	return c
}

// Add appends class to the list when enabled and non-empty.
//
// Any Bulma class name type (a ~string type such as button.IsPrimary)
// can be passed without conversion; the templ runtime renders it as its
// underlying string.
func (c ClassList) Add[E ~string](class E, enabled bool) ClassList {
	if enabled && class != "" {
		c = append(c, string(class))
	}
	return c
}

// AddAll appends every class in classes to the list.
func (c ClassList) AddAll(classes []string) ClassList {
	for _, class := range classes {
		c = append(c, class)
	}
	return c
}

// CSS returns the list in the form templ's class resolver expects.
func (c ClassList) CSS() templ.CSSClasses {
	return templ.CSSClasses(c)
}
