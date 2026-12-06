// Package benchmarks_test measures rendering cost for representative
// components.
//
// Run them with:
//
//	go test ./benchmarks/ -bench . -benchmem
//
// These exist to catch regressions in the shared props and class helpers,
// which sit on the hot path of every component.
package benchmarks_test

import (
	"context"
	"io"
	"testing"

	"github.com/a-h/templ"
	"github.com/alexferl/templaui/components/navbar"
	"github.com/alexferl/templaui/elements/button"
	"github.com/alexferl/templaui/elements/table"
	"github.com/alexferl/templaui/internal/style"
)

func bench(b *testing.B, c templ.Component) {
	b.Helper()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := c.Render(context.Background(), io.Discard); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkButtonZeroProps measures the fixed overhead of rendering a
// component with no configuration.
func BenchmarkButtonZeroProps(b *testing.B) {
	bench(b, button.Button())
}

// BenchmarkButtonFull measures a fully configured component, which
// exercises the class builder on every option.
func BenchmarkButtonFull(b *testing.B) {
	bench(b, button.Button(button.ButtonProps{
		ID:          "submit",
		Color:       button.IsPrimary,
		Size:        button.IsLarge,
		IsRounded:   true,
		IsFullwidth: true,
		Class:       []string{"a", "b"},
	}))
}

// BenchmarkNavbar measures a component with a moderate number of classes.
func BenchmarkNavbar(b *testing.B) {
	bench(b, navbar.Navbar(navbar.NavbarProps{
		Color:         navbar.IsPrimary,
		Fixed:         navbar.FixedTop,
		IsSpaced:      true,
		HasShadow:     true,
		IsBoxed:       true,
		IsTransparent: true,
	}))
}

// BenchmarkClassBuilder isolates the shared class helper so a regression
// there is attributable.
func BenchmarkClassBuilder(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = style.New("button").
			Add("is-primary", true).
			Add("is-large", true).
			Add("is-loading", false).
			AddAll([]string{"a", "b"}).
			String()
	}
}

// BenchmarkDataTable measures render cost scaling with row count.
func BenchmarkDataTable(b *testing.B) {
	rows := make([]int, 100)
	for i := range rows {
		rows[i] = i
	}
	bench(b, table.DataTable(table.DataTableProps[int]{
		Rows: rows,
		Columns: []table.Column[int]{
			{Header: "Number"},
		},
		IsStriped:   true,
		IsHoverable: true,
	}))
}
