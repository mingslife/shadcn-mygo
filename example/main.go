// Example showcases every component in shadcn-mygo on MyGo 1.0.
//
//	go run ./example
package main

import (
	"log"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	c "github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	iconHome = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M15 21v-8a1 1 0 0 0-1-1h-4a1 1 0 0 0-1 1v8"/><path d="M3 10a2 2 0 0 1 .709-1.528l7-5.999a2 2 0 0 1 2.582 0l7 5.999A2 2 0 0 1 21 10v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/></svg>`))
	iconForm = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="18" height="18" x="3" y="3" rx="2"/><path d="M7 8h10"/><path d="M7 12h10"/><path d="M7 16h6"/></svg>`))
	iconData = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 3v16a2 2 0 0 0 2 2h16"/><path d="M18 17V9"/><path d="M13 17V5"/><path d="M8 17v-3"/></svg>`))
	iconNav  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 6h16"/><path d="M4 12h16"/><path d="M4 18h16"/></svg>`))
	iconOver = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="14" height="14" x="8" y="8" rx="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/></svg>`))
	iconFile = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/></svg>`))
)

var sections = []string{
	"All (88)",
	"Overview",
	"Forms",
	"Data",
	"Navigation",
	"Overlays",
	"AI Elements",
	"Utilities",
}

func sectionTitle(title, subtitle string) {
	ui.Column().Style(s.Gap(4)).Children(func() {
		c.H2(title)
		c.Muted(subtitle)
	})
}

func block(title string, content func()) {
	c.Card(func() {
		c.CardHeader(title, "")
		c.CardContent(content)
	})
}

func overviewSection() {
	prog := ui.NewSignal(65.0)
	rtl := ui.NewSignal(false)

	ui.Column().Style(s.Gap(16), s.Width(s.Fill)).Children(func() {
		sectionTitle("Overview & Typography", "Typography, feedback, layout primitives, and direction.")

		block("Typography", func() {
			ui.Column().Style(s.Gap(8)).Children(func() {
				c.H1("Heading 1")
				c.H2("Heading 2")
				c.H3("Heading 3")
				c.H4("Heading 4")
				c.H5("Heading 5")
				c.H6("Heading 6")
				c.Lead("Lead paragraph introducing the shadcn-mygo component library.")
				c.P("Standard body text with clean contrast and spacing.")
				c.Large("Large emphasis text")
				c.Small("Small label text")
				c.Muted("Muted helper text")
				c.InlineCode("go run ./example")
				c.Blockquote("Built for MyGo 1.0 with reactive signals and theme tokens.")
			})
		})

		block("Badges, Kbd, Spinner & Progress", func() {
			ui.Column().Style(s.Gap(12)).Children(func() {
				ui.Row().Style(s.Gap(8), s.Wrap(true), s.Align(s.Center)).Children(func() {
					c.Badge("Default", c.BadgeProps{Variant: c.BadgeDefault})
					c.Badge("Secondary", c.BadgeProps{Variant: c.BadgeSecondary})
					c.Badge("Outline", c.BadgeProps{Variant: c.BadgeOutline})
					c.Badge("Destructive", c.BadgeProps{Variant: c.BadgeDestructive})
					c.Badge("Ghost", c.BadgeProps{Variant: c.BadgeGhost})
					c.Kbd("⌘K")
					c.KbdGroup(func() { c.Kbd("Ctrl"); c.Kbd("Shift"); c.Kbd("P") })
					c.Spinner()
				})
				c.Progress(prog)
				ui.Row().Style(s.Gap(8)).Children(func() {
					c.Button("-10%", c.ButtonProps{Variant: c.ButtonOutline, Size: c.ButtonSizeSM}).OnClick(func() {
						prog.Set(max(0, prog.Peek()-10))
					})
					c.Button("+10%", c.ButtonProps{Variant: c.ButtonOutline, Size: c.ButtonSizeSM}).OnClick(func() {
						prog.Set(min(100, prog.Peek()+10))
					})
				})
			})
		})

		block("Alerts, Empty, Skeleton & AspectRatio", func() {
			ui.Column().Style(s.Gap(12)).Children(func() {
				c.Alert("Heads up!", "All components are migrated to MyGo 1.0.", c.AlertProps{})
				c.Alert("Error", "Something went wrong while saving.", c.AlertProps{Variant: c.AlertDestructive})
				c.Separator(c.SeparatorHorizontal)
				ui.Row().Style(s.Gap(16), s.Align(s.Start)).Children(func() {
					ui.Box().Style(s.Width(220)).Children(func() {
						c.AspectRatio(16.0/9.0, func() {
							ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
								c.Muted("16 : 9 AspectRatio")
							})
						})
					})
					ui.Column().Style(s.Gap(8), s.Grow(1)).Children(func() {
						c.Skeleton().Style(s.Height(16), s.Width(200))
						c.Skeleton().Style(s.Height(16), s.Width(140))
					})
				})
				c.Empty(c.EmptyProps{
					Icon:        iconFile,
					Title:       "No items yet",
					Description: "Create your first record to get started.",
				}, func() {
					c.Button("Create item", c.ButtonProps{Size: c.ButtonSizeSM})
				})
			})
		})

		block("Direction", func() {
			ui.Column().Style(s.Gap(8)).Children(func() {
				c.CheckboxWithLabel(rtl, "Right-to-left (RTL)", c.CheckboxProps{})
				ui.Dynamic(func() {
					dir := c.DirectionLeftToRight
					if rtl.Get() {
						dir = c.DirectionRightToLeft
					}
					c.DirectionProvider(dir, func() {
						c.P("This block respects the active reading direction.")
					})
				})
			})
		})
	})
}

func formsSection() {
	name := ui.NewSignal("")
	email := ui.NewSignal("")
	bio := ui.NewSignal("")
	otp := ui.NewSignal("")
	agree := ui.NewSignal(true)
	notify := ui.NewSignal(true)
	plan := ui.NewSignal("pro")
	vol := ui.NewSignal(50.0)
	country := ui.NewSignal("Taiwan")
	nativeOpt := ui.NewSignal("Go")
	comboVal := ui.NewSignal("React")
	comboOpen := ui.NewSignal(false)
	comboState := c.NewComboboxState()
	pickedDate := ui.NewSignal(time.Now())
	dateOpen := ui.NewSignal(false)
	calDate := ui.NewSignal(time.Now())
	toggleOn := ui.NewSignal(false)
	tgBold := ui.NewSignal(true)
	tgItalic := ui.NewSignal(false)
	tgUnder := ui.NewSignal(false)
	tm := ui.NewSignal(time.Now())

	ui.Column().Style(s.Gap(16), s.Width(s.Fill)).Children(func() {
		sectionTitle("Buttons & Forms", "Interactive inputs, selectors, pickers, and toggles.")

		block("Buttons & ButtonGroup", func() {
			ui.Column().Style(s.Gap(12)).Children(func() {
				ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
					c.Button("Default", c.ButtonProps{})
					c.Button("Secondary", c.ButtonProps{Variant: c.ButtonSecondary})
					c.Button("Outline", c.ButtonProps{Variant: c.ButtonOutline})
					c.Button("Ghost", c.ButtonProps{Variant: c.ButtonGhost})
					c.Button("Link", c.ButtonProps{Variant: c.ButtonLink})
					c.Button("Destructive", c.ButtonProps{Variant: c.ButtonDestructive})
				})
				items := []c.ButtonGroupItem{c.ButtonGroupButton(true), c.ButtonGroupButton(true)}
				c.ButtonGroup(c.ButtonGroupProps{Items: items}, func() {
					c.ButtonGroupStyleItem(c.Button("Left", c.ButtonProps{Variant: c.ButtonOutline}), 0, c.ButtonGroupHorizontal, items)
					c.ButtonGroupStyleItem(c.Button("Right", c.ButtonProps{Variant: c.ButtonOutline}), 1, c.ButtonGroupHorizontal, items)
				})
			})
		})

		block("Inputs, Field & Textarea", func() {
			c.FieldSet("Account Details", func() {
				c.FieldGroup(func() {
					c.Field(c.FieldProps{Label: "Name", Required: true}, func() ui.Element {
						return c.Input(name, c.InputProps{Placeholder: "Your name"})
					})
					c.Field(c.FieldProps{Label: "Email", Description: "Used for notifications."}, func() ui.Element {
						return c.InputGroup(email, c.InputGroupProps{
							Placeholder: "m@example.com",
							Start:       func() { c.InputGroupText("@") },
						})
					})
					c.Field(c.FieldProps{Label: "Time"}, func() ui.Element {
						return c.InputGroupTime(tm, c.InputGroupProps{})
					})
					c.Field(c.FieldProps{Label: "One-time code"}, func() ui.Element {
						return c.InputOTP(otp, c.InputOTPProps{
							Length:    6,
							Separator: 3,
							Filter:    c.InputOTPDigits,
						})
					})
					c.Field(c.FieldProps{Label: "Bio"}, func() ui.Element {
						return c.Textarea(bio, c.TextareaProps{Placeholder: "Write a short bio..."})
					})
					c.Label("Standalone Label", c.LabelProps{})
				})
			})
		})

		block("Choice Controls & Toggles", func() {
			ui.Column().Style(s.Gap(12)).Children(func() {
				c.CheckboxWithLabel(agree, "Accept terms and conditions", c.CheckboxProps{})
				ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
					c.Switch(notify, c.SwitchProps{})
					c.Muted("Enable notifications")
				})
				c.RadioGroup(func() {
					c.RadioGroupItem(plan, "free", "Free", c.RadioGroupProps{})
					c.RadioGroupItem(plan, "pro", "Pro", c.RadioGroupProps{})
					c.RadioGroupItem(plan, "team", "Team", c.RadioGroupProps{})
				})
				ui.Column().Style(s.Gap(4), s.Width(280)).Children(func() {
					c.Muted("Volume")
					c.Slider(vol, 0, 100, c.SliderProps{})
				})
				ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
					c.Toggle(toggleOn, "Pin", c.ToggleProps{Variant: c.ToggleOutline})
					c.ToggleGroup(c.ToggleGroupProps{}, func() {
						c.ToggleGroupItem(tgBold, "B", nil)
						c.ToggleGroupItem(tgItalic, "I", nil)
						c.ToggleGroupItem(tgUnder, "U", nil)
					})
				})
			})
		})

		block("Select, Combobox, DatePicker & Calendar", func() {
			ui.Column().Style(s.Gap(12)).Children(func() {
				ui.Row().Style(s.Gap(12), s.Wrap(true), s.Align(s.Center)).Children(func() {
					c.Select(country, c.SelectProps{
						Options:     []string{"Taiwan", "Japan", "United States", "Germany"},
						Placeholder: "Country",
					})
					c.NativeSelect(nativeOpt, []string{"Go", "Rust", "TypeScript"}, c.NativeSelectProps{})
					c.Combobox(comboVal, comboOpen, comboState, c.ComboboxProps{
						Options:     []string{"React", "Vue", "Svelte", "MyGo"},
						Placeholder: "Framework...",
					})
					c.DatePicker(pickedDate, dateOpen, c.DatePickerProps{Placeholder: "Pick a date"})
				})
				c.Calendar(calDate, c.CalendarProps{})
			})
		})
	})
}

func dataSection() {
	sort := ui.NewSignal(c.DataTableSort{})
	traceOpen := ui.NewSignal(true)
	msgScroll := ui.NewScrollState()
	msgCount := ui.NewSignal(3)

	labels := []string{"Jan", "Feb", "Mar", "Apr", "May"}
	series := []c.ChartSeries{
		{Label: "Desktop", Color: s.Hex("#2563eb"), Values: []float64{186, 305, 237, 273, 209}},
		{Label: "Mobile", Color: s.Hex("#60a5fa"), Values: []float64{80, 200, 120, 190, 130}},
	}
	slices := []c.ChartSlice{
		{Label: "Go", Value: 55, Color: s.Hex("#2563eb")},
		{Label: "CSS", Value: 25, Color: s.Hex("#10b981")},
		{Label: "Other", Value: 20, Color: s.Hex("#f59e0b")},
	}

	ui.Column().Style(s.Gap(16), s.Width(s.Fill)).Children(func() {
		sectionTitle("Data & Display", "Tables, charts, avatars, code blocks, chat & trace UI.")

		block("Table & DataTableSortHeader", func() {
			c.Table(c.TableProps{}, func() {
				c.TableCaption("Recent invoices")
				c.TableHeader(func() {
					c.TableRow(func() {
						c.TableCellElement(func() { c.DataTableSortHeader("Invoice", "id", sort) })
						c.TableHeaderCell("Status")
						c.TableCellElement(func() { c.DataTableSortHeader("Amount", "amount", sort) })
					})
				})
				c.TableBody(func() {
					c.TableSelectedRow(true, func() {
						c.TableCell("INV001")
						c.TableCell("Paid")
						c.TableCell("$250.00")
					})
					c.TableRow(func() {
						c.TableCell("INV002")
						c.TableCell("Pending")
						c.TableCell("$150.00")
					})
				})
			})
		})

		block("Charts", func() {
			ui.Column().Style(s.Gap(16)).Children(func() {
				c.ChartLegend(series)
				c.ChartBar(labels, series, c.ChartProps{Height: 160, Grid: true, Axis: true, Tooltip: true})
				ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Grow(1)).Children(func() {
						c.ChartArea(labels, series, c.ChartProps{Height: 140, Grid: true, Axis: true, Tooltip: true})
					})
					c.ChartDonut(slices, "100%", "Total")
				})
			})
		})

		block("Avatars, Items & Attachments", func() {
			ui.Column().Style(s.Gap(12)).Children(func() {
				ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
					c.Avatar(c.AvatarProps{Fallback: "SG", Badge: true})
					c.AvatarGroup(func() {
						c.Avatar(c.AvatarProps{Fallback: "AL", Ring: true})
						c.Avatar(c.AvatarProps{Fallback: "BT", Ring: true})
						c.AvatarGroupCount(c.AvatarCountProps{Text: "+3"})
					})
				})
				c.Item(c.ItemProps{Variant: c.ItemOutline}, func() {
					c.ItemMedia(func() { c.Avatar(c.AvatarProps{Fallback: "MG"}) })
					c.ItemContent(func() {
						c.ItemTitle("MyGo 1.0")
						c.ItemDescription("Reactive desktop UI framework for Go.")
					})
					c.ItemActions(func() {
						c.Button("View", c.ButtonProps{Variant: c.ButtonOutline, Size: c.ButtonSizeSM})
					})
				})
				c.Attachment(c.AttachmentProps{
					Title:       "migration-notes.md",
					Description: "12 KB · Ready",
					State:       c.AttachmentDone,
				})
			})
		})

		block("CodeBlock, Marker & Trace", func() {
			ui.Column().Style(s.Gap(12)).Children(func() {
				c.CodeBlock(func() {
					c.CodeBlockHeader("main.go", iconFile, func() {
						c.CodeBlockCopyButton("ui.NewSignal(0)")
					})
					c.CodeBlockContent("n := ui.NewSignal(0)\nn.Set(1)", c.CodeBlockContentProps{LineNumbers: true})
				})
				c.Marker(c.MarkerDefault, func() {
					c.MarkerIcon(iconFile)
					c.MarkerContent("Milestone reached")
				})
				c.Trace(func() {
					c.TraceLine(iconFile, "Load go.mod", "v1.0.0-beta.14", c.TraceDone)
					c.TraceCollapsible(traceOpen, iconFile, "Run tests", "56 packages", c.TraceDone, func() {
						c.Muted("go test -count=1 ./...")
					})
				})
			})
		})

		block("Bubble, Message & MessageScroller", func() {
			ui.Box().Style(s.Height(180)).Children(func() {
				c.MessageScroller(msgScroll, msgCount, func() {
					c.MessageGroup(func() {
						c.Message(c.MessageStart, func() { c.MessageAvatar("AI") }, func() {
							c.MessageHeader("Assistant")
							c.MessageContent(c.MessageStart, func() {
								c.Bubble(c.BubbleProps{Variant: c.BubbleMuted}, "Migration to MyGo 1.0 is complete.")
							})
						})
						c.Message(c.MessageEnd, func() { c.MessageAvatar("ME") }, func() {
							c.MessageContent(c.MessageEnd, func() {
								c.Bubble(c.BubbleProps{Variant: c.BubbleDefault, Align: c.BubbleEnd}, "Awesome, thanks!")
							})
							c.MessageFooter("Just now")
						})
					})
				})
			})
		})
	})
}

func navigationSection() {
	acc1 := ui.NewSignal(true)
	acc2 := ui.NewSignal(false)
	collOpen := ui.NewSignal(false)
	carIdx := ui.NewSignal(0)
	cmdState := c.NewCommandState()
	navOpen := ui.NewSignal(false)
	menuFile := ui.NewSignal(false)
	menuOpt := ui.NewSignal(true)
	page := ui.NewSignal(1)
	split := ui.NewSignal(float32(50))
	tab := ui.NewSignal(0)
	qState := c.NewQuestionnaireState()

	ui.Column().Style(s.Gap(16), s.Width(s.Fill)).Children(func() {
		sectionTitle("Navigation & Layout", "Menus, tabs, accordion, carousel, command palette, and wizard.")

		block("Breadcrumb, Menubar & NavigationMenu", func() {
			ui.Column().Style(s.Gap(12)).Children(func() {
				c.Breadcrumb(c.BreadcrumbProps{
					Items: []c.BreadcrumbItem{
						{Label: "Home", Link: true},
						{Label: "Components", Link: true},
						{Label: "Showcase"},
					},
				})
				c.Menubar([]c.MenubarMenu{
					{
						Title: "File",
						Open:  menuFile,
						Content: func() {
							c.DropdownMenuItem("New", c.DropdownMenuItemProps{Shortcut: "⌘N"})
							c.MenubarCheckItem("Auto Save", menuOpt)
							c.DropdownMenuSeparator()
							c.DropdownMenuItem("Exit", c.DropdownMenuItemProps{})
						},
					},
				})
				c.NavigationMenu([]c.NavigationMenuItem{
					{
						Label: "Docs",
						Open:  navOpen,
						Panel: func() {
							c.NavigationMenuColumn("Getting Started", func() {
								c.NavigationMenuLink(iconFile, "Installation", "Add shadcn-mygo to your Go module.")
							})
						},
					},
					{Label: "Components", Active: true},
				})
			})
		})

		block("Tabs, Accordion, Collapsible & Pagination", func() {
			ui.Column().Style(s.Gap(12)).Children(func() {
				c.Tabs(tab, []string{"General", "Security", "Billing"})
				c.AccordionSingle([]c.AccordionItem{
					{Title: "Is it compatible with MyGo 1.0?", Open: acc1},
					{Title: "Are all tests passing?", Open: acc2},
				}, func(i int) {
					if i == 0 {
						c.P("Yes, all 69 packages compile cleanly.")
					} else {
						c.P("Yes, go test -count=1 ./... passes.")
					}
				})
				c.Collapsible(collOpen, "Toggle extra details", func() {
					c.Muted("Hidden content revealed by Collapsible.")
				})
				c.Pagination(page, 8, c.PaginationProps{})
			})
		})

		block("Carousel", func() {
			p := c.CarouselProps{Index: carIdx, Width: 320, Height: 100, Loop: true}
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				c.CarouselPrev(p, 3)
				c.Carousel(p, []func(){
					func() {
						ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() { c.H3("Slide 1") })
					},
					func() {
						ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() { c.H3("Slide 2") })
					},
					func() {
						ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() { c.H3("Slide 3") })
					},
				})
				c.CarouselNext(p, 3)
			})
		})

		block("Resizable & ScrollArea", func() {
			ui.Box().Style(s.Height(120)).Children(func() {
				c.ResizableGroup(split, c.ResizableHorizontal,
					func() {
						c.ResizablePane(func() {
							c.ScrollArea(c.ScrollAreaProps{Height: 110}, func() {
								ui.Column().Style(s.Gap(4), s.Padding(8)).Children(func() {
									for i := 1; i <= 8; i++ {
										ui.Textf("Scrollable item %d", i)
									}
								})
							})
						})
					},
					func() {
						c.ResizablePane(func() {
							ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
								c.Muted("Right pane")
							})
						})
					},
				)
			})
		})

		block("Command & Questionnaire", func() {
			ui.Column().Style(s.Gap(16)).Children(func() {
				c.Command(cmdState, c.CommandProps{}, func() {
					c.CommandGroup("Suggestions", func() {
						c.CommandItem("Calendar", c.CommandItemProps{Icon: iconNav})
						c.CommandItem("Search", c.CommandItemProps{Icon: iconData})
					})
				})
				c.Separator(c.SeparatorHorizontal)
				c.Questionnaire([]c.QuestionnaireQuestion{
					{Title: "Favorite language?", Choices: []string{"Go", "Rust", "TypeScript"}},
					{Title: "Tools you use", Multi: true, Choices: []string{"MyGo", "shadcn-mygo"}},
				}, qState, func() {
					c.ToastShow("Questionnaire", "Submitted!")
				})
			})
		})
	})
}

func overlaysSection() {
	dlgOpen := ui.NewSignal(false)
	alertOpen := ui.NewSignal(false)
	sheetOpen := ui.NewSignal(false)
	drawerOpen := ui.NewSignal(false)
	popOpen := ui.NewSignal(false)
	hoverOpen := ui.NewSignal(false)
	ddOpen := ui.NewSignal(false)
	ddCheck := ui.NewSignal(true)
	ctxOpen := ui.NewSignal(false)

	ui.Column().Style(s.Gap(16), s.Width(s.Fill)).Children(func() {
		sectionTitle("Overlays & Menus", "Dialogs, sheets, popovers, tooltips, dropdowns, context menus, and toasts.")

		block("Triggers", func() {
			ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
				c.Button("Open Dialog", c.ButtonProps{}).OnClick(func() { dlgOpen.Set(true) })
				c.Button("Open AlertDialog", c.ButtonProps{Variant: c.ButtonDestructive}).OnClick(func() { alertOpen.Set(true) })
				c.Button("Open Sheet", c.ButtonProps{Variant: c.ButtonOutline}).OnClick(func() { sheetOpen.Set(true) })
				c.Button("Open Drawer", c.ButtonProps{Variant: c.ButtonOutline}).OnClick(func() { drawerOpen.Set(true) })
				c.Button("Show Toast", c.ButtonProps{Variant: c.ButtonSecondary}).OnClick(func() {
					c.ToastShow("Saved", "Changes have been saved.")
				})

				popBtn := c.Button("Popover", c.ButtonProps{Variant: c.ButtonOutline}).OnClick(func() {
					popOpen.Set(!popOpen.Peek())
				})
				c.Popover(popBtn, popOpen, c.PopoverProps{Width: 220}, func() {
					c.P("Popover content.")
				})

				tipBtn := c.Button("Tooltip", c.ButtonProps{Variant: c.ButtonGhost})
				c.Tooltip(tipBtn, "Helpful tooltip text")

				hcBtn := c.Button("HoverCard", c.ButtonProps{Variant: c.ButtonLink})
				c.HoverCard(hcBtn, hoverOpen, c.HoverCardProps{}, func() {
					c.P("Preview details shown on hover.")
				})

				ddBtn := c.Button("DropdownMenu", c.ButtonProps{Variant: c.ButtonOutline}).OnClick(func() {
					ddOpen.Set(!ddOpen.Peek())
				})
				c.DropdownMenu(ddBtn, ddOpen, c.DropdownMenuProps{}, func() {
					c.DropdownMenuLabel("Actions")
					c.DropdownMenuItem("Edit", c.DropdownMenuItemProps{Shortcut: "⌘E"})
					c.DropdownMenuCheckItem("Show toolbar", ddCheck)
					c.DropdownMenuSeparator()
					c.DropdownMenuItem("Delete", c.DropdownMenuItemProps{Destructive: true})
				})
			})
		})

		block("ContextMenu", func() {
			area := ui.Row().Style(
				s.Height(100), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center),
				s.BorderWidth(1), s.Radius(8),
				s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
			).Children(func() {
				c.Muted("Right-click anywhere inside this box")
			})
			c.ContextMenu(area, ctxOpen, c.ContextMenuProps{}, func() {
				c.ContextMenuItem("Copy", c.ContextMenuItemProps{Shortcut: "⌘C"})
				c.ContextMenuItem("Paste", c.ContextMenuItemProps{Shortcut: "⌘V"})
			})
		})
	})

	c.Dialog(dlgOpen, c.DialogProps{Title: "Example Dialog"}, func() {
		c.DialogHeader("Edit Profile", "Update your display preferences.")
		c.Muted("Dialog body content.")
		c.DialogFooter(func() {
			c.Button("Close", c.ButtonProps{Variant: c.ButtonOutline}).OnClick(func() { dlgOpen.Set(false) })
		})
	})
	c.AlertDialog(alertOpen, "Are you sure?", "This action cannot be undone.", func() {
		c.Button("Cancel", c.ButtonProps{Variant: c.ButtonOutline}).OnClick(func() { alertOpen.Set(false) })
		c.Button("Continue", c.ButtonProps{Variant: c.ButtonDestructive}).OnClick(func() { alertOpen.Set(false) })
	})
	c.Sheet(sheetOpen, c.SheetProps{Side: c.SheetRight, Size: 320, Title: "Details"}, func() {
		c.SheetHeader("Inspector", "Side sheet drawer.")
		c.P("Sheet content goes here.")
	})
	c.Drawer(drawerOpen, c.DrawerProps{SwipeDirection: c.DrawerDown, Height: 300, Title: "Move Goal"}, func() {
		c.DrawerHeader("Move Goal", "Drag the handle down or click Done to close.")
		c.Muted("Daily target: 350 calories")
		c.DrawerFooter(func() {
			c.Button("Done", c.ButtonProps{}).OnClick(func() { drawerOpen.Set(false) })
		})
	})
}

func aiElementsSection() {
	promptVal := ui.NewSignal("")
	modelVal := ui.NewSignal("gemini-2.5-pro")
	modelOpen := ui.NewSignal(false)
	ctxOpen := ui.NewSignal(false)
	citeOpen := ui.NewSignal(false)
	reasonOpen := ui.NewSignal(true)
	cotOpen := ui.NewSignal(true)
	srcOpen := ui.NewSignal(true)
	confirmSt := ui.NewSignal(c.ConfirmationPending)
	planOpen := ui.NewSignal(true)
	queueOpen := ui.NewSignal(true)
	taskOpen := ui.NewSignal(true)
	toolOpen := ui.NewSignal(true)
	subOpen := ui.NewSignal(true)
	traceOpen := ui.NewSignal(true)
	folderOpen := ui.NewSignal(true)
	fileSel := ui.NewSignal("components/drawer/drawer.go")
	suiteOpen := ui.NewSignal(true)

	ui.Column().Style(s.Gap(16), s.Width(s.Fill)).Children(func() {
		sectionTitle("AI Elements", "All 20 shadcn/ui AI Elements components on MyGo 1.0.")

		block("Chat, PromptInput, ModelSelector, Context & Suggestions", func() {
			ui.Column().Style(s.Gap(12), s.Width(s.Fill)).Children(func() {
				c.Chat(c.ChatProps{Height: 320}, func() {
					c.ChatHeader(func() {
						c.H5("AI Assistant")
						ui.Box().Style(s.Grow(1))
						c.ContextCard(ctxOpen, c.ContextUsage{
							UsedTokens:    48200,
							MaxTokens:     128000,
							InputTokens:   36000,
							OutputTokens:  12200,
							EstimatedCost: "$0.14",
						})
					})
					c.ChatBody(func() {
						c.Checkpoint(c.CheckpointProps{Label: "Checkpoint · 2m ago"}, func() {
							c.CheckpointAction("Restore", func() { c.ToastShow("Checkpoint", "Restored") })
						})
						ui.Row().Style(s.Gap(6), s.Align(s.Center), s.Wrap(true)).Children(func() {
							c.P("MyGo 1.0 uses fine-grained signals for reactive updates.")
							c.InlineCitation(citeOpen, "", []c.InlineCitationSource{
								{Title: "egoist/mygo", URL: "https://github.com/egoist/mygo", Description: "MyGo 1.0 desktop UI framework"},
							})
						})
						c.Suggestions(func() {
							c.Suggestion("Explain signals", func() { promptVal.Set("Explain signals") })
							c.Suggestion("Generate tests", func() { promptVal.Set("Generate tests") })
						})
					})
					c.ChatFooter(func() {
						c.PromptInput(promptVal, c.PromptInputProps{
							Toolbar: func() {
								c.ModelSelector(modelVal, modelOpen, c.ModelSelectorProps{
									Models: []c.ModelSelectorModel{
										{ID: "gemini-2.5-pro", Name: "Gemini 2.5 Pro", Provider: "Google"},
										{ID: "claude-sonnet", Name: "Claude Sonnet", Provider: "Anthropic"},
									},
								})
							},
							OnSubmit: func(text string) {
								c.ToastShow("Prompt Sent", text)
								promptVal.Set("")
							},
						})
					})
				})
			})
		})

		block("Reasoning, ChainOfThought, Sources & Task", func() {
			ui.Column().Style(s.Gap(12), s.Width(s.Fill)).Children(func() {
				c.Reasoning(reasonOpen, c.ReasoningProps{Duration: 3}, func() {
					ui.Text("Verified all 88 component packages compile cleanly with go vet and mygo vet.")
				})
				c.ChainOfThought(cotOpen, "Chain of Thought", func() {
					c.ChainOfThoughtStep("Inspect repository", "Scanned components/", c.ChainOfThoughtComplete, nil, func() {
						c.ChainOfThoughtSearchResults("drawer", "shimmer", "scrollfade")
					})
					c.ChainOfThoughtStep("Run full test suite", "go test -count=1 ./...", c.ChainOfThoughtComplete, nil)
				})
				c.Sources(srcOpen, []c.SourceItem{
					{Title: "shadcn/ui Docs", URL: "https://ui.shadcn.com/docs/components"},
					{Title: "MyGo", URL: "https://github.com/egoist/mygo"},
				})
				c.Task(taskOpen, "Updating exports", func() {
					c.TaskItem("Edited", "components/components.go", "example/main.go")
				})
			})
		})

		block("Plan, Queue & Confirmation", func() {
			ui.Column().Style(s.Gap(12), s.Width(s.Fill)).Children(func() {
				c.Plan(planOpen, c.PlanProps{Title: "Release Plan", Description: "Upgrade to MyGo 1.0"}, func() {
					c.P("1. Implement remaining components")
					c.P("2. Run go test and mygo vet")
				})
				c.Queue(func() {
					c.QueueSection(queueOpen, "Tasks", 2, func() {
						c.QueueItem("Add Drawer component", "Draggable bottom sheet", true)
						c.QueueItem("Add AI Elements", "20 new packages", true)
					})
				})
				c.Confirmation(confirmSt, c.ConfirmationProps{
					Title:       "Run command",
					Description: "go test -count=1 ./...",
				})
			})
		})

		block("Tool, Subagent, FileTree, Terminal, StackTrace & TestResults", func() {
			ui.Column().Style(s.Gap(12), s.Width(s.Fill)).Children(func() {
				c.Tool(toolOpen, c.ToolProps{
					Name:       "run_tests",
					State:      c.ToolCompleted,
					Parameters: `{"pkg":"./..."}`,
					Output:     "ok (all packages passed)",
				})
				c.Subagent(subOpen, c.SubagentProps{
					Name:        "Codebase Researcher",
					Description: "Audited component parity",
					Status:      c.SubagentDone,
				}, func() {
					c.Muted("All 88 component packages verified.")
				})
				c.FileTree(func() {
					c.FileTreeFolder("components", folderOpen, func() {
						c.FileTreeFile("components/drawer/drawer.go", "drawer.go", fileSel)
						c.FileTreeFile("components/tool/tool.go", "tool.go", fileSel)
					})
				})
				c.Terminal("$ go test -count=1 ./...\nok  github.com/mingslife/shadcn-mygo/...", c.TerminalProps{Title: "Shell", Height: 100})
				c.StackTrace(traceOpen, c.StackTraceProps{
					ErrorType: "ExampleError",
					Message:   "sample stack trace preview",
					Frames: []c.StackTraceFrame{
						{Function: "main.appView", File: "example/main.go", Line: 613},
						{Function: "runtime.main", File: "runtime/proc.go", Line: 271, Internal: true},
					},
				})
				c.TestResults([]c.TestResultsSuite{
					{
						Name: "components/drawer",
						Open: suiteOpen,
						Cases: []c.TestResultsCase{
							{Name: "TestDrawerOpensAndCloses", Status: c.TestPassed, Duration: "36ms"},
							{Name: "TestShimmerRenders", Status: c.TestPassed, Duration: "28ms"},
						},
					},
				})
			})
		})
	})
}

func utilitiesSection() {
	ui.Column().Style(s.Gap(16), s.Width(s.Fill)).Children(func() {
		sectionTitle("Utilities", "ScrollFade and Shimmer utilities.")

		block("Shimmer", func() {
			ui.Column().Style(s.Gap(8)).Children(func() {
				c.Shimmer("Generating component showcase...", c.ShimmerProps{FontSize: 15})
			})
		})

		block("ScrollFade", func() {
			c.ScrollFade(c.ScrollFadeProps{Height: 140}, func() {
				ui.Column().Style(s.Gap(6), s.Padding(16, 8)).Children(func() {
					for i := 1; i <= 12; i++ {
						ui.Textf("ScrollFade item %d", i)
					}
				})
			})
		})
	})
}

func appView() {
	theme.Apply()
	active := ui.NewSignal(0)
	collapsed := ui.NewSignal(false)
	dark := ui.NewSignal(false)

	icons := []*ui.SVG{iconHome, iconFile, iconForm, iconData, iconNav, iconOver, iconData, iconFile}

	render := func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Background })),
		).Children(func() {
			sbProps := c.SidebarProps{Width: 220, Collapsed: collapsed}
			c.Sidebar(sbProps, func() {
				c.SidebarHeaderBar(sbProps, "shadcn-mygo", func() {})
				c.SidebarContent(func() {
					c.SidebarGroup("Components", func() {
						ui.Dynamic(func() {
							cur := active.Get()
							for i, name := range sections {
								i, name := i, name
								c.SidebarItem(name, c.SidebarItemProps{
									Icon:      icons[i],
									Active:    cur == i,
									Collapsed: collapsed,
								}).OnClick(func() {
									active.Set(i)
								})
							}
						})
					})
				})
				c.SidebarSeparator()
				c.SidebarFooter(func() {
					c.SidebarItem("Toggle Theme", c.SidebarItemProps{
						Collapsed: collapsed,
					}).OnClick(func() {
						dark.Set(!dark.Peek())
					})
				})
			})

			ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(func() {
				ui.Row().Style(
					s.Padding(12, 20), s.Gap(12), s.Align(s.Center),
					s.BorderWidth(0, 0, 1, 0),
					s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
				).Children(func() {
					c.SidebarTrigger(sbProps)
					c.H4("Component Showcase")
					ui.Box().Style(s.Grow(1))
					c.Button("Light / Dark", c.ButtonProps{Variant: c.ButtonOutline, Size: c.ButtonSizeSM}).OnClick(func() {
						dark.Set(!dark.Peek())
					})
				})

				ui.Dynamic(func() {
					cur := active.Get()
					c.ScrollArea(c.ScrollAreaProps{}, func() {
						ui.Column().Style(s.Padding(24), s.Gap(24), s.Width(s.Fill)).Children(func() {
							switch cur {
							case 0:
								overviewSection()
								c.Separator(c.SeparatorHorizontal)
								formsSection()
								c.Separator(c.SeparatorHorizontal)
								dataSection()
								c.Separator(c.SeparatorHorizontal)
								navigationSection()
								c.Separator(c.SeparatorHorizontal)
								overlaysSection()
								c.Separator(c.SeparatorHorizontal)
								aiElementsSection()
								c.Separator(c.SeparatorHorizontal)
								utilitiesSection()
							case 1:
								overviewSection()
							case 2:
								formsSection()
							case 3:
								dataSection()
							case 4:
								navigationSection()
							case 5:
								overlaysSection()
							case 6:
								aiElementsSection()
							case 7:
								utilitiesSection()
							}
						})
					}).Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill))
				})
			})
		})

		c.ToastHost()
	}
	ui.Dynamic(func() {
		if dark.Get() {
			theme.WithTokens(theme.Dark(), render).Style(s.Width(s.Fill), s.Height(s.Fill))
		} else {
			theme.WithTokens(theme.Light(), render).Style(s.Width(s.Fill), s.Height(s.Fill))
		}
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "shadcn-mygo Showcase (MyGo 1.0)",
			Width:   1180,
			Height:  800,
			Content: ui.View(appView),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
