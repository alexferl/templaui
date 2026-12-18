# TemplaUI

[![Go Reference](https://pkg.go.dev/badge/github.com/alexferl/templaui.svg)](https://pkg.go.dev/github.com/alexferl/templaui)
[![Release](https://img.shields.io/github/v/release/alexferl/templaui)](https://github.com/alexferl/templaui/releases/latest)
[![Coverage Status](https://coveralls.io/repos/github/alexferl/templaui/badge.svg?branch=master)](https://coveralls.io/github/alexferl/templaui?branch=master)

A Go library providing [Bulma](https://bulma.io/) components for the [templ](https://templ.guide) templating language.

## Requirements
- Go 1.27+

## Installation
```shell
go get github.com/alexferl/templaui
```

## Usage
`hello.templ`:
```templ
package main

import (
	"github.com/alexferl/templaui"
	"github.com/alexferl/templaui/elements/tag"
	"github.com/alexferl/templaui/elements/title"
	"github.com/alexferl/templaui/layout/container"
)

templ Hello() {
	@templaui.Document(templaui.DocumentProps{
		Title:       "My TemplaUI App",
		Description: "A Hello World example showcasing Bulma components",
	}) {
		@container.Container() {
			@title.Title(title.TitleProps{Size: title.Is1}) {
				Hello, World!
			}
			@title.Subtitle(title.SubtitleProps{Size: title.Is4}) {
				Built with TemplaUI & Bulma CSS
			}
			@tag.Tags() {
				@tag.Tag(tag.TagProps{Color: tag.IsPrimary}) {
					Go
				}
				@tag.Tag(tag.TagProps{Color: tag.IsInfo}) {
					Templ
				}
				@tag.Tag(tag.TagProps{Color: tag.IsSuccess}) {
					Bulma
				}
			}
		}
	}
}
```

`main.go`:
```go
package main

import (
    "fmt"
    "net/http"

    "github.com/a-h/templ"
)

func main() {
    http.Handle("/", templ.Handler(Hello()))
    fmt.Println("Listening on :3000")
    http.ListenAndServe(":3000", nil)
}
```

## Self-hosting Bulma

By default, `Document` loads Bulma from the CDN. To serve the stylesheet
yourself, import the embedded copy and serve it under `/static/css/`:

```go
import "github.com/alexferl/templaui/bulma"

mux.Handle("/static/css/", http.StripPrefix("/static/css/", http.FileServerFS(bulma.FS())))
```

Then enable local loading in the document:

```templ
@templaui.Document(templaui.DocumentProps{
	Title: "My TemplaUI App",
	Bulma: templaui.BulmaCSSProps{UseLocal: true},
}) {
	// ...
}
```

`UseLocal` defaults to `templaui.DefaultBulmaLocalPath`, which is
`"/static/css/" + bulma.AssetPath`. If the files are served elsewhere, set
`LocalPath` explicitly:

```go
Bulma: templaui.BulmaCSSProps{
	UseLocal:  true,
	LocalPath: "/assets/" + bulma.AssetPath,
},
```

The `bulma` package is separate from the root package, so applications that
load Bulma from the CDN do not embed the stylesheet. Importing it adds the
minified CSS to the binary. `bulma.Version` and `bulma.SRI` identify the
embedded release; `templaui.BulmaVersion` and `templaui.BulmaSRI` expose the
same values used for the CDN default.

Routers with an `fs.FS` helper can serve `bulma.FS()` directly. For example,
zerohttp:

```go
app.FilesFS("/static/css/", bulma.FS(), ".")
```

## Documentation and live examples

The `examples/showcase` directory is a documentation site built with TemplaUI
itself. It covers every package with live markup, working interactive
components and copyable snippets. It is published at
<https://alexferl.github.io/templaui/>.

```shell
make showcase                          # http://localhost:8080
go run ./examples/showcase -addr :3000 # choose the address
make showcase-export                   # static HTML in dist/
go run ./examples/showcase -base /templaui -out dist # for a project Pages subpath
```

The `pages` workflow builds the static site and deploys it whenever `master`
changes.

## Features

TemplaUI implements the full Bulma 1.0.4 feature set:

| Category | Packages |
|---|---|
| Elements | `anchor`, `block`, `box`, `button`, `content`, `deletebutton`, `div`, `icon`, `image`, `loader`, `notification`, `paragraph`, `progress`, `skeleton`, `span`, `table`, `tag`, `title` |
| Components | `breadcrumb`, `card`, `dropdown`, `list`, `menu`, `message`, `modal`, `navbar`, `pagination`, `panel`, `tabs` |
| Form | `checkbox`, `file`, `input`, `radio`, `selectfield`, `textarea` plus `control`, `field`, `fieldset`, `label`, `help` |
| Columns & Grid | `columns`, `grid` (smart grid, fixed grid, cells) |
| Layout | `container`, `footer`, `hero`, `level`, `media`, `section` |
| Helpers | `color`, `spacing`, `typography`, `visibility`, `flexbox`, `other`, `aspect-ratio`, `border`, `float`, `gap`, `overflow`, `position`, `palette`, `navbar`, `theme` |

Two conformance tests bracket the class surface. One checks that every class
the library can emit exists in Bulma 1.0.4's CSS, so a typo or a stale class
fails CI. The other checks the reverse: every class Bulma defines is either
emitted or listed in `knownUnemitted`, so a missing feature cannot hide
behind a passing build. Run `make bulma-classes` to regenerate the class
fixture when updating Bulma.

### Shared style types

`Color`, `Size`, `Alignment`, `GroupSize`, `Variant` and `Theme` are defined
once in `internal/style`. Component packages alias them, so their values are
interchangeable, and each package keeps its usual constant names:

```go
button.Button(button.ButtonProps{Color: tag.IsPrimary}) { Save }
```

Packages with additional scales (`columns`, `title`, `image`, `paragraph`,
`hero`, `section`, `tabs`) declare their extra constants locally.
`columns.Size` stays a distinct type because its constants are suffixes
(`half`) that the component prefixes with `is-` or `is-offset-`.

### Theming

```templ
@templaui.Document(templaui.DocumentProps{
    Title:     "My App",
    DataTheme: "dark",  // data-theme="dark" on <html>
})
```

Documents follow the browser's `prefers-color-scheme` preference when
`DataTheme` is empty. Set `DataTheme` to `"light"` or `"dark"` to force a
scheme for the whole page.

Bulma also defines the same schemes as the `theme-light` and `theme-dark`
classes, which work on any element. `Themed` wraps that form so a subtree
can use a different scheme from its page:

```templ
@templaui.Themed(templaui.ThemedProps{Theme: templaui.SchemeDark}) {
    @card.Card() {
        // Renders with the dark scheme on a light page.
    }
}
```

Override Bulma's CSS variables with `Theme`, passed as head content so it is
emitted after Bulma's stylesheet:

```templ
@templaui.Document(
    templaui.DocumentProps{Title: "My App"},
    templaui.Theme(templaui.ThemeProps{
        Primary:    templaui.MustHex("#00d1b2"),
        Radius:     "0.5rem",
        FontFamily: "Inter, sans-serif",
    }),
) {
    // ...
}
```

Colors can also be built with `templaui.HSL` or `templaui.ParseHex`, and
`Variables` accepts any other Bulma variable. Use `Selector` to scope an
override (for example `"[data-theme=dark]"`), `MediaQuery` to wrap it in a
media query, and `ThemeCSS` to serve the same rules as an external
stylesheet when inline styles are not allowed by your CSP.

### Skeletons

```templ
@button.Button(button.ButtonProps{IsSkeleton: true}) { Save }

@skeleton.Block()
@skeleton.Lines(skeleton.LinesProps{Count: 3})
```

`is-skeleton` is also available on tags, notifications, icons, images,
delete buttons, content blocks, titles/subtitles, checkboxes, inputs,
and textareas. Titles and subtitles additionally support `HasSkeleton`,
which skeletonizes only the inner text.

When using a fixed navbar, offset the page content on the body:

```templ
@templaui.Document(templaui.DocumentProps{
    BodyClass: []string{string(helpers.HasNavbarFixedTop)},
})
```

### Interactivity

Bulma is CSS-only, so components that toggle a class at runtime ship the
JavaScript needed to do it. It is opt-in, emitted through templ's
`ComponentScript`, and deduplicated across the page.

```templ
@navbar.Navbar() {
    @navbar.NavbarBrand() {
        @navbar.NavbarBurger(navbar.NavbarBurgerProps{IsInteractive: true})
    }
    @navbar.NavbarMenu(navbar.NavbarMenuProps{ID: "navbar-menu"}) {
        // items
    }
}
```

The same `IsInteractive` and `TargetID` options are available on
`navbar.NavbarBurger` (toggles the menu), `dropdown.DropdownTrigger`
(toggles the dropdown), `modal.ModalClose` (closes the modal) and
`file.File` (mirrors selected file names into a `file.FileName`).

Menus default to `id="navbar-menu"`. When a page has more than one navbar,
give each menu a unique ID and set the same value as its burger's
`TargetID`; otherwise the IDs collide and every burger toggles the first
menu.

`navbar.NavbarBurger` and `dropdown.DropdownTrigger` also close their menu
on an item click, a click outside, or Escape. Set `IsInteractive` on
`modal.Modal` itself to close it on background click or Escape and restore
focus to whatever was focused when it opened:

```templ
@modal.Modal(modal.ModalProps{ID: "my-modal", IsInteractive: true}) {
    @modal.ModalBackground()
    @modal.ModalContent() { // ... }
    @modal.ModalClose(modal.ModalCloseProps{IsInteractive: true, TargetID: "my-modal"})
}
```

For custom controls, use the scripts directly as event handlers:

```templ
<button onclick={ interactive.AddScript("my-modal") }>Open</button>
<button onclick={ interactive.RemoveScript("my-modal") }>Close</button>
```

When your app already has CSP enabled, pass a nonce through the render
context and templ will add it to the generated `<script>` tags.

### Accessibility

Components render the semantics their markup can carry:

- Breadcrumb and pagination render labelled navigation landmarks by
  default; navbar and menu accept an `AriaLabel`, which overrides or
  supplies the label.
- `dropdown.DropdownButton` adds `aria-haspopup`, `aria-expanded` and
  `aria-controls` to a dropdown trigger, and the interactive scripts keep
  `aria-expanded` in sync for dropdowns and navbar burgers. Navbar links
  expose `aria-expanded` from their `IsActive` state.
- `navbar.NavbarBurger` renders Bulma's four hamburger bars (hidden from
  screen readers) unless you pass children, and `tabindex="0"` unless you
  supply one. Its script forwards Enter and Space to the click handler, so
  the burger works from the keyboard.
- Disabled pagination links render `is-disabled`, `aria-disabled="true"`
  and `tabindex="-1"` with no href, instead of an invalid `disabled`
  attribute on an anchor.
- `modal.Modal` renders `role="dialog"` and `aria-modal="true"`; set
  `AriaLabel` or `AriaLabelledBy` to name the dialog. With `IsInteractive`,
  it moves focus inside, traps Tab, closes on Escape, and restores focus —
  including for a modal that is already open when the script attaches.
- Dropdown and navbar scripts return focus to their trigger when Escape
  closes them.
- `deletebutton.Delete` and `modal.ModalClose` default to the accessible labels
  "Delete" and "Close"; override them with `AriaLabel`.
- `icon.Icon` and `form.Icon` are decorative by default (`aria-hidden`);
  give them an `AriaLabel` when they convey meaning. Skeleton placeholders
  are hidden from screen readers.
- Loading buttons set `aria-busy="true"`, and file name outputs use
  `aria-live="polite"`.

Anything else can be passed through `Attributes`. Explicit attribute
values win over component defaults, so they are never emitted twice.

### Generic data components

For data-driven markup, `table.DataTable`, `list.List`, and the navigation
components' typed lists render from typed data:

```templ
@table.DataTable(table.DataTableProps[User]{
    Rows: users,
    Columns: []table.Column[User]{
        {Header: "Name", Render: func(u User) templ.Component { return nameCell(u) }},
        {Header: "Email"}, // Renders the row value with fmt.Sprint
    },
    IsStriped: true,
})

@list.List(list.ListProps[string]{Items: tags})
```

When `Render` is nil, the row or item value is rendered with `fmt.Sprint`,
so `T` can be any type: stringable values render directly, and types with a
`String()` method use it. Use `Render` for cells that need markup.

The navigation components have list forms too, so a trail or menu can come
from data instead of hand-written `<ul>` markup:

```templ
@breadcrumb.BreadcrumbItems(breadcrumb.ItemsProps{
    Items: []breadcrumb.Item{
        {Label: "Home", Href: "/"},
        {Label: "Components", Href: "/components"},
        {Label: "Breadcrumb", IsActive: true},
    },
})

@menu.MenuItems(menu.ItemsProps{AriaLabel: "Sections", Items: []menu.Item{
    {Label: "Dashboard", Href: "/dashboard", IsActive: true},
    {Label: "Settings", Href: "/settings", Children: []menu.Item{
        {Label: "Profile", Href: "/settings/profile"},
    }},
}})

@tabs.TabsItems(tabs.ItemsProps{IsBoxed: true, Items: []tabs.Item{
    {Label: "Pictures", Href: "/pictures", IsActive: true},
    {Label: "Music", Href: "/music"},
}})

@pagination.PaginationItems(pagination.ItemsProps{
    Current: page,
    Total:   pages,
    Href:    func(p int) string { return fmt.Sprintf("/posts?page=%d", p) },
})

@panel.PanelItems(panel.ItemsProps{Heading: "Tags", Links: []panel.Link{
    {Label: "Go", Href: "/tags/go", IsActive: true},
}})
```

`PaginationItems` collapses long ranges into first/last pages, a window
around the current page, and ellipses, and disables the previous/next links
at the ends of the range. The component forms (`Breadcrumb`, `Menu`,
`Tabs`, `Pagination`, `Panel`) remain available for fully hand-written
markup, and the typed lists are built on them.

## Versioning

TemplaUI follows semantic versioning. Exported API remains compatible within
the major version; deprecated symbols are kept for at least one minor release
before removal.
