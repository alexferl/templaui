package main

const quickStart = `package main

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/alexferl/templaui"
	"github.com/alexferl/templaui/elements/title"
)

templ Hello() {
	@templaui.Document(templaui.DocumentProps{Title: "Hello"}) {
		@title.Title(title.TitleProps{Size: title.Is1}) {
			Hello, TemplaUI!
		}
	}
}

func main() {
	http.Handle("/", templ.Handler(Hello()))
	http.ListenAndServe(":3000", nil)
}`

const documentSnippet = `@templaui.Document(templaui.DocumentProps{
	Title:       "My App",
	Description: "Built with TemplaUI",
	DataTheme:   "dark", // data-theme="dark" on <html>
}) {
	// page content
}`

const themeSnippet = `@templaui.Document(
	templaui.DocumentProps{Title: "My App"},
	templaui.Theme(templaui.ThemeProps{
		Primary:    templaui.MustHex("#00d1b2"),
		Radius:     "0.5rem",
		FontFamily: "Inter, sans-serif",
		Variables:  map[string]string{"body-size": "1.1rem"},
	}),
) {
	// page content
}`

const scopedThemeSnippet = `templaui.Theme(templaui.ThemeProps{
	Selector: "[data-theme=dark]",
	Primary:  templaui.HSL(12, 100, 60),
})`

const themedSnippet = `@templaui.Themed(templaui.ThemedProps{Theme: templaui.SchemeDark}) {
	@card.Card() {
		// Renders with Bulma's dark scheme, even on a light page.
	}
}

// Force a scheme for the whole page instead:
@templaui.Document(templaui.DocumentProps{DataTheme: "dark"}) { ... }`

const interactiveNavbarSnippet = `@navbar.Navbar(navbar.NavbarProps{AriaLabel: "Main navigation"}) {
	@navbar.NavbarBrand() {
		@navbar.NavbarBurger(navbar.NavbarBurgerProps{IsInteractive: true})
	}
	@navbar.NavbarMenu() {
		// links
	}
}`

const dropdownSnippet = `@dropdown.Dropdown(dropdown.DropdownProps{ID: "actions"}) {
	@dropdown.DropdownTrigger(dropdown.DropdownTriggerProps{
		IsInteractive: true,
		TargetID:    "actions",
	}) {
		@dropdown.DropdownButton(dropdown.DropdownButtonProps{
			TargetID: "actions",
		}) {
			Actions
		}
	}
	@dropdown.DropdownMenu() {
		@dropdown.DropdownContent() {
			@dropdown.DropdownItem(dropdown.DropdownItemProps{}) { Edit }
			@dropdown.DropdownItem(dropdown.DropdownItemProps{}) { Delete }
		}
	}
}`

const modalSnippet = `@button.Button(button.ButtonProps{
	Kind: button.KindAnchor,
	Attributes: templ.Attributes{
		"href":    "#",
		"onclick": interactive.AddScript("confirm-modal"),
	},
}) {
	Open modal
}

@modal.Modal(modal.ModalProps{
	ID:             "confirm-modal",
	IsInteractive:    true,
	AriaLabelledBy: "confirm-title",
}) {
	@modal.ModalBackground()
	@modal.ModalContent() {
		<p id="confirm-title" class="title is-4">Are you sure?</p>
		@modal.ModalClose(modal.ModalCloseProps{TargetID: "confirm-modal", IsInteractive: true})
	}
}`

const buttonKindSnippet = `@button.Button(button.ButtonProps{Kind: button.KindAnchor}) {
	Rendered as <a>
}

@button.Button(button.ButtonProps{Kind: button.KindInput, Type: "submit"})`

const dataSnippet = `@table.DataTable(table.DataTableProps[string]{
	Rows: []string{"Alex", "Sam", "Riley"},
	Columns: []table.Column[string]{
		{Header: "Name"},
	},
})`

const accessibilitySnippet = `@modal.Modal(modal.ModalProps{
	ID:             "confirm-modal",
	IsInteractive:    true,
	AriaLabelledBy: "confirm-title",
}) {
	// role="dialog" aria-modal="true" and focus management are built in
}`
