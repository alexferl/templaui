// Package style provides shared helpers for building Bulma class attributes.
package style

import "strings"

// Class is a builder for a Bulma class attribute.
//
// Unlike templ.CSSClasses it renders a plain string, which avoids the
// per-item type switch and slice allocation of the templ class resolver.
// The zero value is ready to use.
//
//	class={ style.New("button").
//		Add(p.Size, p.Size != "").
//		Add("is-loading", p.IsLoading).
//		AddAll(p.Class).
//		String() }
type Class []string

// New starts a class list with the given unconditional class names.
func New(classes ...string) Class {
	c := make(Class, 0, len(classes))
	return append(c, classes...)
}

// Add appends class to the list when enabled and non-empty.
//
// Any Bulma class name type (a ~string type such as button.IsPrimary or
// title.Is1) can be passed without conversion.
func (c Class) Add[E ~string](class E, enabled bool) Class {
	if enabled && class != "" {
		c = append(c, string(class))
	}
	return c
}

// AddAll appends every class in classes to the list.
func (c Class) AddAll(classes []string) Class {
	return append(c, classes...)
}

// String returns the class names separated by spaces.
func (c Class) String() string {
	return strings.Join(c, " ")
}
