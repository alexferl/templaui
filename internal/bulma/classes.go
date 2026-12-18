// Package bulma supplies Bulma metadata and the class-name fixture used by
// the conformance test.
//
// It is deliberately small: ParseClasses extracts the set of class names
// that appear in Bulma CSS selectors, so the test can assert that every
// class this library emits is actually defined by Bulma.
package bulma

import "strings"

// ParseClasses returns every class name that appears in a selector in css.
//
// Selectors nested in at-rules such as @media are included. At-rule
// preludes, declarations, comments and quoted strings are not. Escaped
// characters are unescaped, so ".is-gap-0\\.5" yields "is-gap-0.5".
func ParseClasses(css string) map[string]struct{} {
	classes := make(map[string]struct{})
	stylesheet := stripComments(css)

	start := 0
	var quote byte
	for i := 0; i < len(stylesheet); i++ {
		c := stylesheet[i]
		if quote != 0 {
			switch c {
			case '\\':
				i++
			case quote:
				quote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			quote = c
		case '{':
			prelude := strings.TrimSpace(stylesheet[start:i])
			if !strings.HasPrefix(prelude, "@") {
				for _, name := range selectorClasses(prelude) {
					classes[name] = struct{}{}
				}
			}
			start = i + 1
		case '}', ';':
			start = i + 1
		}
	}

	return classes
}

// stripComments removes /* ... */ comments while leaving quoted strings
// untouched, since URLs and content values may contain comment markers.
func stripComments(css string) string {
	var b strings.Builder
	b.Grow(len(css))
	var quote byte
	for i := 0; i < len(css); i++ {
		c := css[i]
		if quote != 0 {
			b.WriteByte(c)
			switch c {
			case '\\':
				if i+1 < len(css) {
					i++
					b.WriteByte(css[i])
				}
			case quote:
				quote = 0
			}
			continue
		}
		if c == '"' || c == '\'' {
			quote = c
			b.WriteByte(c)
			continue
		}
		if c == '/' && i+1 < len(css) && css[i+1] == '*' {
			end := strings.Index(css[i+2:], "*/")
			if end < 0 {
				return b.String()
			}
			i += 2 + end + 1
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

// selectorClasses returns the class names in one selector (or selector
// list), skipping quoted attribute values and pseudo selectors.
func selectorClasses(selector string) []string {
	var classes []string
	var quote byte
	for i := 0; i < len(selector); i++ {
		c := selector[i]
		if quote != 0 {
			switch c {
			case '\\':
				i++
			case quote:
				quote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			quote = c
		case '.':
			name, end := identifier(selector, i+1)
			if name != "" {
				classes = append(classes, name)
			}
			i = end - 1
		}
	}
	return classes
}

// identifier reads a CSS identifier starting at i, unescaping backslash
// escapes, and returns it with the index just past its end.
func identifier(s string, i int) (string, int) {
	var b strings.Builder
	for i < len(s) {
		c := s[i]
		if c == '\\' && i+1 < len(s) {
			b.WriteByte(s[i+1])
			i += 2
			continue
		}
		if !isIdentifierChar(c) {
			break
		}
		b.WriteByte(c)
		i++
	}
	return b.String(), i
}

func isIdentifierChar(c byte) bool {
	return c == '-' || c == '_' ||
		c >= 'a' && c <= 'z' ||
		c >= 'A' && c <= 'Z' ||
		c >= '0' && c <= '9' ||
		c >= 0x80
}
