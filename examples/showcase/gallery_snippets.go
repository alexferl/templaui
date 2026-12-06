package main

// Code samples for the gallery pages. They mirror the live examples above
// them and stay short enough to scan.

const buttonsSnippet = `@button.Buttons() {
	@button.Button(button.ButtonProps{Color: button.IsPrimary}) { Primary }
	@button.Button(button.ButtonProps{Color: button.IsInfo, IsOutlined: true}) { Outlined }
	@button.Button(button.ButtonProps{Color: button.IsSuccess, IsRounded: true}) { Rounded }
	@button.Button(button.ButtonProps{IsLoading: true}) { Loading }
}

@button.Buttons(button.ButtonsProps{HasAddons: true}) {
	@button.Button(button.ButtonProps{Color: button.IsLink}) { Edit }
	@button.Button(button.ButtonProps{Color: button.IsLink}) { View }
	@button.Button(button.ButtonProps{Color: button.IsDanger}) { Delete }
}`

const tagsSnippet = `@tag.Tags() {
	@tag.Tag(tag.TagProps{Color: tag.IsPrimary}) { Go }
	@tag.Tag(tag.TagProps{Color: tag.IsLight}) { templ }
	@tag.Tag(tag.TagProps{Color: tag.IsSuccess, HasDelete: true}) { Bulma }
	@tag.Tag(tag.TagProps{Color: tag.IsLink, IsRounded: true}) { Rounded }
}`

const notificationSnippet = `@notification.Notification(notification.NotificationProps{
	Color: notification.IsInfo,
	Role:  "note",
}) {
	<p>A notification with an info color.</p>
}

@notification.Notification(notification.NotificationProps{
	IsSkeleton: true,
}) {
	<p>This content is still loading.</p>
}`

const messageSnippet = `@message.Message(message.MessageProps{Color: message.IsWarning}) {
	@message.MessageHeader() {
		<p>Heads up</p>
	}
	@message.MessageBody() {
		<p>Messages pair a colored header with a body section.</p>
	}
}`

const progressSnippet = `@progress.Progress(progress.ProgressProps{
	Value:    65,
	HasValue: true,
	AriaLabel: "Example progress",
	Color:     progress.IsPrimary,
})

// Without Value the bar is indeterminate.
@progress.Progress(progress.ProgressProps{
	AriaLabel: "Indeterminate example",
	Color:     progress.IsInfo,
})`

const skeletonSnippet = `@skeleton.Block()
@skeleton.Lines(skeleton.LinesProps{Count: 3})`

const iconSnippet = `@icon.Icon(icon.IconProps{TextColor: helpers.IsPrimary, Size: icon.IsMedium}) {
	<i class="bx bx-home"></i>
}

@icon.IconText() {
	@icon.Icon() {
		<i class="bx bx-check"></i>
	}
	<span>Icon with text</span>
}`

const loaderSnippet = `@loader.Loader()
@deletebutton.Delete()
@deletebutton.Delete(deletebutton.DeleteProps{Size: deletebutton.IsLarge, AriaLabel: "Remove item"})`

const imageSnippet = `@image.Image(image.ImageProps{Size: image.Is128x128, IsRounded: true}) {
	<img src="/avatar.png" alt="Placeholder avatar"/>
}

@image.Image(image.ImageProps{Ratio: image.Is16by9, HasRatio: true}) {
	<img src="/banner.png" alt="Placeholder banner"/>
}`

const titlesSnippet = `@title.Title(title.TitleProps{Size: title.Is3}) { Title 3 }
@title.Subtitle(title.SubtitleProps{Size: title.Is5}) { Subtitle 5 }

@content.Content() {
	<p>Content styles nested HTML with Bulma's typography rules.</p>
}

@paragraph.Paragraph(paragraph.ParagraphProps{
	Size:      paragraph.IsSize4,
	TextColor: paragraph.HasTextPrimary,
}) {
	A large, colored paragraph.
}`

const linksSnippet = `@anchor.Anchor(anchor.AnchorProps{
	Href:      "/elements",
	TextColor: anchor.HasTextPrimary,
}) {
	Internal link
}

@anchor.ExternalLink(anchor.ExternalLinkProps{Href: "https://bulma.io"}) {
	Bulma
}

@anchor.EmailLink(anchor.EmailLinkProps{
	Email:   "me@example.com",
	Subject: "Hello",
	Body:    "Sent from the gallery",
}) {
	Email us
}`

const listSnippet = `@list.List(list.ListProps[string]{
	Items: []string{"One", "Two", "Three"},
})

@list.List(list.ListProps[int]{
	Items:     []int{1, 2, 3},
	IsOrdered: true,
})`

const breadcrumbSnippet = `@breadcrumb.BreadcrumbItems(breadcrumb.ItemsProps{
	Items: []breadcrumb.Item{
		{Label: "TemplaUI", Href: "/"},
		{Label: "Components", Href: "/components"},
		{Label: "Breadcrumb", IsActive: true},
	},
})`

const cardSnippet = `@card.Card() {
	@card.CardHeader() {
		@card.CardHeaderTitle() { Card title }
		@card.CardHeaderIcon() {
			@deletebutton.Delete()
		}
	}
	@card.CardContent() {
		<div class="content">Cards group related content.</div>
	}
	@card.CardFooter() {
		@card.CardFooterItem() {
			@anchor.Anchor(anchor.AnchorProps{Href: "#"}) { Save }
		}
	}
}`

const menuSnippet = `@menu.MenuItems(menu.ItemsProps{
	AriaLabel: "Example menu",
	Items: []menu.Item{
		{Label: "Dashboard", Href: "/dashboard", IsActive: true},
		{Label: "Settings", Href: "/settings", Children: []menu.Item{
			{Label: "Profile", Href: "/settings/profile"},
			{Label: "Billing", Href: "/settings/billing"},
		}},
	},
})`

const paginationSnippet = `@pagination.PaginationItems(pagination.ItemsProps{
	Current: page,
	Total:   pages,
	Href: func(page int) string {
		return fmt.Sprintf("/posts?page=%d", page)
	},
})`

const panelSnippet = `@panel.PanelItems(panel.ItemsProps{
	Heading: "Related",
	Color:   panel.IsPrimary,
	Links: []panel.Link{
		{Label: "Components", Href: "/components", IsActive: true},
		{Label: "Elements", Href: "/elements"},
	},
})`

const tabsSnippet = `@tabs.TabsItems(tabs.ItemsProps{
	Items: []tabs.Item{
		{Label: "Pictures", Href: "/pictures", IsActive: true},
		{Label: "Music", Href: "/music"},
	},
})

@tabs.TabsItems(tabs.ItemsProps{IsBoxed: true, Items: items})`

const inputSnippet = `@form.Field() {
	@form.Label(form.LabelProps{For: "email"}) { Email }
	@form.Control() {
		@input.Input(input.InputProps{
			ID:          "email",
			Type:        input.TypeEmail,
			Name:        "email",
			Placeholder: "you@example.com",
		})
	}
	@form.Help() { We will never share your address. }
}

@form.Control(form.ControlProps{HasIconsLeft: true}) {
	@input.Input(input.InputProps{Type: input.TypeSearch, IsRounded: true})
	@form.Icon(form.IconProps{Position: form.IsLeft}) {
		<i class="bx bx-search"></i>
	}
}`

const textareaSelectSnippet = `@form.Field() {
	@form.Label(form.LabelProps{For: "message"}) { Message }
	@form.Control() {
		@textarea.Textarea(textarea.TextareaProps{
			ID:          "message",
			Name:        "message",
			Placeholder: "Say hello",
			Rows:        4,
		})
	}
}

@form.Field() {
	@form.Control() {
		@selectfield.Select() {
			@selectfield.SelectElement(selectfield.SelectElementProps{ID: "country"}) {
				@selectfield.Option(selectfield.OptionProps{Value: "go"}) { Go }
			}
		}
	}
}`

const fileSnippet = `@file.File(file.FileProps{HasName: true, IsBoxed: true}) {
	@file.FileLabel() {
		@file.FileInput(file.FileInputProps{Name: "attachment"})
		@file.FileCTA() {
			@file.FileText() { Choose a file... }
		}
		@file.FileName() { No file selected }
	}
}`

const checkboxesRadiosSnippet = `@form.Control() {
	@checkbox.Checkboxes() {
		@checkbox.Checkbox(checkbox.CheckboxProps{Name: "terms"}) {
			I agree to the terms
		}
		@checkbox.Checkbox(checkbox.CheckboxProps{Name: "newsletter", Checked: true}) {
			Send me the newsletter
		}
	}
}

@form.Control() {
	@radio.Radios() {
		@radio.Radio(radio.RadioProps{Name: "plan", Value: "free", Checked: true}) {
			Free
		}
		@radio.Radio(radio.RadioProps{Name: "plan", Value: "pro"}) {
			Pro
		}
	}
}`

const horizontalFieldSnippet = `@form.Field(form.FieldProps{IsHorizontal: true}) {
	@form.FieldLabel() {
		@form.Label(form.LabelProps{For: "name"}) { Name }
	}
	@form.FieldBody() {
		@form.Control() {
			@input.Input(input.InputProps{ID: "name", Placeholder: "Alex"})
		}
	}
}`

const fieldsetSnippet = `@form.Fieldset() {
	@form.Legend() { Preferences }
	@form.Field() {
		@form.Control() {
			@checkbox.Checkbox(checkbox.CheckboxProps{Name: "updates"}) {
				Product updates
			}
		}
	}
}`

const loadingSkeletonSnippet = `@form.Control(form.ControlProps{IsLoading: true}) {
	@input.Input(input.InputProps{Placeholder: "Saving..."})
}

@form.Control() {
	@input.Input(input.InputProps{IsSkeleton: true})
}`

const containerSnippet = `@container.Container(container.ContainerProps{
	Responsive: container.IsMaxDesktop,
}) {
	// content capped at the desktop breakpoint
}`

const sectionSnippet = `@section.Section(section.SectionProps{Size: section.IsMedium}) {
	// content with responsive vertical padding
}`

const heroSnippet = `@hero.Hero(hero.HeroProps{Color: hero.IsInfo, Size: hero.IsSmall}) {
	@hero.HeroBody() {
		@container.Container() {
			@title.Title(title.TitleProps{Size: title.Is3}) { Hero title }
			@title.Subtitle(title.SubtitleProps{Size: title.Is5}) {
				A hero groups a headline with call-to-action content.
			}
			@button.Button(button.ButtonProps{
				Color:      button.IsPrimary,
				IsInverted: true,
			}) { Learn more }
		}
	}
}`

const heroVideoSnippet = `@hero.Hero(hero.HeroProps{
	Color: hero.IsDark,
	Size:  hero.IsMedium,
	Class: []string{string(helpers.IsRelative)},
}) {
	@hero.Video(hero.VideoProps{IsTransparent: true}) {
		<video autoplay loop muted playsinline>
			<source src="/bg.mp4" type="video/mp4"/>
		</video>
	}
	@hero.HeroBody() {
		// content
	}
}`

const navbarStructureSnippet = `@navbar.Navbar() {
	@navbar.NavbarBrand() {
		@navbar.NavbarTabs() {
			@navbar.NavbarItem(navbar.NavbarItemProps{IsTab: true}) { Tab }
		}
		@navbar.NavbarBurger(navbar.NavbarBurgerProps{
			IsInteractive: true,
			TargetID:      "structure-menu",
		})
	}
	@navbar.NavbarMenu(navbar.NavbarMenuProps{ID: "structure-menu"}) {
		@navbar.NavbarStart() { /* links */ }
		@navbar.NavbarContent() {
			<input class="input" type="search"/>
		}
		@navbar.NavbarEnd() { /* controls */ }
	}
}`

const footerSnippet = `@footer.Footer() {
	<p class="has-text-centered">A footer with centered content.</p>
}`

const levelSnippet = `@level.Level() {
	@level.LevelLeft() {
		@level.LevelItem() {
			<div class="has-text-centered">
				<p class="is-size-7 has-text-weight-semibold">Downloads</p>
				<p class="title is-4">1,024</p>
			</div>
		}
	}
	@level.LevelRight() {
		@level.LevelItem() {
			@button.Button(button.ButtonProps{Color: button.IsPrimary}) {
				View repository
			}
		}
	}
}`

const mediaSnippet = `@media.Media() {
	@media.MediaLeft() {
		@image.Image(image.ImageProps{Size: image.Is64x64}) {
			<img src="/avatar.png" alt="Placeholder avatar"/>
		}
	}
	@media.MediaContent() {
		<p class="title is-5">TemplaUI</p>
		<p>The media object pairs an image with content.</p>
	}
}`

const columnsSnippet = `@columns.Columns() {
	@columns.Column(columns.ColumnProps{Size: columns.Size4}) {
		<div class="box">is-4</div>
	}
	@columns.Column(columns.ColumnProps{Size: columns.Size4}) {
		<div class="box">is-4</div>
	}
	@columns.Column(columns.ColumnProps{Size: columns.Size4}) {
		<div class="box">is-4</div>
	}
}`

const responsiveColumnsSnippet = `@columns.Columns(columns.ColumnsProps{IsMultiline: true}) {
	@columns.Column(columns.ColumnProps{
		Size:        columns.Size12,
		SizeTablet:  columns.Size8,
		SizeDesktop: columns.Size6,
	}) {
		<div class="box">Full width on mobile, two thirds on tablet.</div>
	}
}`

const smartGridSnippet = `@grid.Grid(grid.GridProps{ColMin: grid.ColMin12}) {
	for _, label := range []string{"One", "Two", "Three", "Four", "Five"} {
		<div class="box">{ label }</div>
	}
}`

const fixedGridSnippet = `@grid.FixedGrid(grid.FixedGridProps{
	Cols3:       true,
	Cols2Tablet: true,
	Cols1Mobile: true,
}) {
	// cells
}`

const gridCellsSnippet = `@grid.Grid(grid.GridProps{ColMin: grid.ColMin8}) {
	@grid.Cell(grid.CellProps{ColSpan: 2}) {
		<div class="box">Spans two columns</div>
	}
	@grid.Cell() {
		<div class="box">One column</div>
	}
	@grid.Cell(grid.CellProps{ColStart: 1, ColEnd: 3}) {
		<div class="box">Explicit start and end</div>
	}
	// tablet-only / desktop-only / widescreen-only variants exist too.
	@grid.Cell(grid.CellProps{ColSpanTabletOnly: 2, ColSpanDesktop: 1}) {
		<div class="box">Two columns on tablet only</div>
	}
}`

const textColorsSnippet = `@div.Div(div.DivProps{Class: []string{string(helpers.HasTextPrimary)}}) {
	has-text-primary
}
@div.Div(div.DivProps{Class: []string{string(helpers.HasTextDanger)}}) {
	has-text-danger
}`

const backgroundColorsSnippet = `@div.Div(div.DivProps{Class: []string{
	string(helpers.HasBackgroundInfo),
	string(helpers.HasTextInfoInvert),
	string(helpers.P3),
}}) {
	has-background-info
}`

const typographySnippet = `@div.Div(div.DivProps{Class: []string{string(helpers.IsItalic)}}) {
	Italic text
}
@div.Div(div.DivProps{Class: []string{string(helpers.HasTextCentered)}}) {
	Centered text
}`

const spacingSnippet = `@div.Div(div.DivProps{Class: []string{
	string(helpers.HasBackgroundInfoSoft),
	string(helpers.P3),
	string(helpers.MT4),
}}) {
	p-3 mt-4
}`

const flexboxSnippet = `@div.Div(div.DivProps{Class: []string{
	string(helpers.IsFlex),
	string(helpers.IsJustifyContentSpaceBetween),
	string(helpers.IsAlignItemsCenter),
	string(helpers.P3),
}}) {
	<span>Left</span>
	<span>Center</span>
	<span>Right</span>
}`

const visibilitySnippet = `@div.Div(div.DivProps{Class: []string{string(helpers.IsHiddenTablet)}}) {
	Hidden on tablet
}

// Visible only to screen readers.
@div.Div(div.DivProps{Class: []string{string(helpers.IsSrOnly)}}) {
	Only visible to screen readers
}`

const bordersSnippet = `@div.Div(div.DivProps{Class: []string{
	string(helpers.HasRadiusLarge),
	string(helpers.HasBackgroundInfoSoft),
	string(helpers.P3),
}}) {
	has-radius-large
}`
