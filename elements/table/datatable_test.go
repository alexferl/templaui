package table

import (
	"context"
	"strconv"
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

func TestDataTable(t *testing.T) {
	tests := []struct {
		name   string
		render func() templ.Component
		expect string
	}{
		{
			name: "String rows without columns",
			render: func() templ.Component {
				return DataTable(DataTableProps[string]{Rows: []string{"a", "b"}})
			},
			expect: `<table class="table"><tbody><tr></tr><tr></tr></tbody></table>`,
		},
		{
			name: "Int rows with text cells",
			render: func() templ.Component {
				return DataTable(DataTableProps[int]{
					Rows:    []int{1, 2},
					Columns: []Column[int]{{Header: "N"}, {Header: "M"}},
				})
			},
			expect: `<table class="table"><thead><tr><th scope="col">N</th><th scope="col">M</th></tr></thead><tbody><tr><td>1</td><td>1</td></tr><tr><td>2</td><td>2</td></tr></tbody></table>`,
		},
		{
			name: "Custom renderer",
			render: func() templ.Component {
				return DataTable(DataTableProps[int]{
					Rows: []int{7},
					Columns: []Column[int]{
						{Header: "X", Render: func(v int) templ.Component {
							return templ.Raw("<b>bold</b>")
						}},
					},
				})
			},
			expect: `<table class="table"><thead><tr><th scope="col">X</th></tr></thead><tbody><tr><td><b>bold</b></td></tr></tbody></table>`,
		},
		{
			name: "All modifiers",
			render: func() templ.Component {
				return DataTable(DataTableProps[string]{
					ID:          "t1",
					Class:       []string{"foo"},
					Caption:     "Cap",
					Rows:        []string{"r"},
					IsBordered:  true,
					IsFullwidth: true,
					IsNarrow:    true,
					IsStriped:   true,
					IsHoverable: true,
					IsVCentered: true,
					Attributes:  templ.Attributes{"data-x": "y"},
				})
			},
			expect: `<table id="t1" class="table is-bordered is-fullwidth is-narrow is-striped is-hoverable is-vcentered foo" data-x="y"><caption>Cap</caption><tbody><tr></tr></tbody></table>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := render(t, tt.render()); got != tt.expect {
				t.Errorf("expected:\n%s\ngot:\n%s", tt.expect, got)
			}
		})
	}
}

func TestDataTableZeroProps(t *testing.T) {
	if got := render(t, DataTable[string]()); got != `<table class="table"><tbody></tbody></table>` {
		t.Errorf("unexpected output: %s", got)
	}
}

type person struct {
	Name string
	Age  int
}

func (p person) String() string { return p.Name }

func TestDataTableStructRows(t *testing.T) {
	// Regression test: DataTable used to constrain T to stringable types,
	// which made the documented Render-based custom cell path impossible
	// for structs.
	tbl := DataTable(DataTableProps[person]{
		Columns: []Column[person]{
			{Header: "Name"}, // fmt.Sprint uses the String method
			{Header: "Age", Render: func(p person) templ.Component {
				return templ.Raw(strconv.Itoa(p.Age))
			}},
		},
		Rows: []person{{Name: "Alex", Age: 42}},
	})

	got := render(t, tbl)
	want := `<table class="table"><thead><tr><th scope="col">Name</th><th scope="col">Age</th></tr></thead><tbody><tr><td>Alex</td><td>42</td></tr></tbody></table>`
	if got != want {
		t.Errorf("expected:\n%s\ngot:\n%s", want, got)
	}
}
