package table_test

import (
	"context"
	"fmt"
	"strings"

	"github.com/a-h/templ"
	"github.com/alexferl/templaui/elements/table"
)

type user struct {
	Name  string
	Email string
}

// cell renders a value as escaped text. Hand-written templ files would use a
// templ component here instead.
func cell(text string) templ.Component {
	return templ.Raw(templ.EscapeString(text))
}

func ExampleDataTable() {
	tbl := table.DataTable(table.DataTableProps[string]{
		Caption: "Emails",
		Columns: []table.Column[string]{
			{Header: "Email"},
		},
		Rows: []string{"alex@example.com"},
	})

	var b strings.Builder
	if err := tbl.Render(context.Background(), &b); err != nil {
		panic(err)
	}
	html := b.String()

	fmt.Println(strings.Contains(html, `<caption>Emails</caption>`))
	fmt.Println(strings.Contains(html, `<th scope="col">Email</th>`))
	fmt.Println(strings.Contains(html, `<td>alex@example.com</td>`))

	// Output:
	// true
	// true
	// true
}

func ExampleDataTable_customCells() {
	users := []user{{Name: "Alex", Email: "alex@example.com"}}

	tbl := table.DataTable(table.DataTableProps[user]{
		Columns: []table.Column[user]{
			// Render produces the cell content for a row.
			{Header: "Name", Render: func(u user) templ.Component { return cell(u.Name) }},
			{Header: "Email", Render: func(u user) templ.Component { return cell(u.Email) }},
		},
		Rows: users,
	})

	var b strings.Builder
	if err := tbl.Render(context.Background(), &b); err != nil {
		panic(err)
	}
	html := b.String()

	fmt.Println(strings.Contains(html, `<td>Alex</td>`))
	fmt.Println(strings.Contains(html, `<td>alex@example.com</td>`))

	// Output:
	// true
	// true
}
