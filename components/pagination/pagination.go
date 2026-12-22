// Package pagination is the shadcn/ui Pagination for MyGo: page links with
// Previous and Next either side, and an ellipsis where the trail is long.
package pagination

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	btn "github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/components/direction"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Props configures the control.
type Props struct {
	// Siblings is how many pages show either side of the current one; 0 uses 1.
	Siblings int
}

// LinkProps configures one page link, as PaginationLink's props.
type LinkProps struct {
	// Active marks the current page: an outline button with aria-current=page.
	Active bool
	// Href opens the url when clicked, as the anchor's href.
	Href string
}

var (
	chevronLeft  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m15 18-6-6 6-6"/></svg>`))
	chevronRight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
	more         = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/><circle cx="5" cy="12" r="1"/></svg>`))
)

// Root draws the centered pagination bar, as Pagination's nav: build Content
// inside.
func Root(c *ui.Context, content func()) ui.Element {
	e := ui.Row(c).Center().Gap(2).Role(ui.RoleNavigation)
	e.Label("Pagination")
	e.Children(content)
	return e
}

// Content lays the items in a row, gap 2, as PaginationContent.
func Content(c *ui.Context, content func()) ui.Element {
	e := ui.Row(c).AlignItems(ui.Center).Gap(2).Shrink(0)
	e.Children(content)
	return e
}

// Item wraps one entry of the trail, as PaginationItem.
func Item(c *ui.Context, content func()) ui.Element {
	e := ui.Row(c).Shrink(0)
	e.Children(content)
	return e
}

// Link draws one page link, as PaginationLink: a ghost icon button, outlined
// and marked current when Active.
func Link(c *ui.Context, label string, p LinkProps) ui.Element {
	variant := btn.Ghost
	if p.Active {
		variant = btn.Outline
	}
	e := btn.Button(c, label, btn.ButtonProps{
		Variant: variant, Size: btn.SizeIcon, Href: p.Href, Title: label,
	})
	if p.Active {
		e.Current(ui.CurrentPage)
	}
	return e
}

// Previous draws the previous-page control with its chevron and label, as
// PaginationPrevious; an empty text uses "Previous". Its chevron mirrors in
// RTL.
func Previous(c *ui.Context, text string) ui.Element {
	return previous(c, text, false)
}

func previous(c *ui.Context, text string, disabled bool) ui.Element {
	if text == "" {
		text = "Previous"
	}
	icon := chevronLeft
	if direction.RTL(c) {
		icon = chevronRight
	}
	// pl-1.5 overrides the icon's side padding, as cn-pagination-previous.
	return btn.Button(c, text, btn.ButtonProps{
		Variant: btn.Ghost, Size: btn.SizeDefault, Icon: icon,
		Disabled: disabled, Title: "Go to previous page",
	}).PaddingStart(6)
}

// Next draws the next-page control with its label and chevron, as
// PaginationNext; an empty text uses "Next". Its chevron mirrors in RTL.
func Next(c *ui.Context, text string) ui.Element {
	return next(c, text, false)
}

func next(c *ui.Context, text string, disabled bool) ui.Element {
	if text == "" {
		text = "Next"
	}
	icon := chevronRight
	if direction.RTL(c) {
		icon = chevronLeft
	}
	// pr-1.5 overrides the icon's side padding, as cn-pagination-next.
	return btn.Button(c, text, btn.ButtonProps{
		Variant: btn.Ghost, Size: btn.SizeDefault, Icon: icon, IconEnd: true,
		Disabled: disabled, Title: "Go to next page",
	}).PaddingEnd(6)
}

// Ellipsis draws the ellipsis between page links, as PaginationEllipsis: a
// 32 box with the dots, hidden from assistive technology.
func Ellipsis(c *ui.Context) ui.Element {
	e := ui.Row(c).Size(32, 32).Center().AccessHidden(true)
	e.Children(func() {
		ui.Icon(c, more).FontSize(16).TextColor(theme.TokensOf(c).Foreground)
	})
	return e
}

// Pagination draws the pages of count, marking page (1-based) current, and
// writes the page clicked into *page. It composes Root, Content, Item, Link,
// Previous, Next and Ellipsis the way the docs' example does.
func Pagination(c *ui.Context, page *int, count int, p Props) ui.Element {
	siblings := p.Siblings
	if siblings <= 0 {
		siblings = 1
	}
	return Root(c, func() {
		Content(c, func() {
			Item(c, func() {
				if b := previous(c, "Previous", *page <= 1); b.Clicked() {
					*page--
				}
			})
			for _, n := range trail(*page, count, siblings) {
				n := n
				Item(c, func() {
					if n == 0 {
						Ellipsis(c)
						return
					}
					if b := Link(c, strconv.Itoa(n), LinkProps{Active: n == *page}); b.Clicked() {
						*page = n
					}
				})
			}
			Item(c, func() {
				if b := next(c, "Next", *page >= count); b.Clicked() {
					*page++
				}
			})
		})
	})
}

// trail lists the pages to show, 0 standing for an ellipsis: the first, the
// last, and those within siblings of the current one.
func trail(page, count, siblings int) []int {
	if count <= 0 {
		return nil
	}
	shown := map[int]bool{}
	add := func(n int) {
		if n >= 1 && n <= count {
			shown[n] = true
		}
	}
	add(1)
	add(count)
	for n := page - siblings; n <= page+siblings; n++ {
		add(n)
	}
	out := make([]int, 0, count)
	last := 0
	for n := 1; n <= count; n++ {
		if !shown[n] {
			continue
		}
		if last != 0 && n-last > 1 {
			out = append(out, 0)
		}
		out = append(out, n)
		last = n
	}
	return out
}
