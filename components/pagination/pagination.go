// Package pagination is the shadcn/ui Pagination for MyGo: page links with
// Previous and Next either side, and an ellipsis where the trail is long.
package pagination

import (
	"strconv"

	s "github.com/egoist/mygo/style"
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
func Root(content func()) ui.Element {
	e := ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(2)).Role(ui.RoleNavigation)
	e.Label("Pagination")
	e.Children(content)
	return e
}

// Content lays the items in a row, gap 2, as PaginationContent.
func Content(content func()) ui.Element {
	e := ui.Row().Style(s.Align(s.Center), s.Gap(2), s.NoShrink(true))
	e.Children(content)
	return e
}

// Item wraps one entry of the trail, as PaginationItem.
func Item(content func()) ui.Element {
	e := ui.Row().Style(s.NoShrink(true))
	e.Children(content)
	return e
}

// Link draws one page link, as PaginationLink: a ghost icon button, outlined
// and marked current when Active.
func Link(label string, p LinkProps) ui.Element {
	variant := btn.Ghost
	if p.Active {
		variant = btn.Outline
	}
	e := btn.Button(label, btn.ButtonProps{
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
func Previous(text string) ui.Element {
	return previous(text, false)
}

func previous(text string, disabled bool) ui.Element {
	if text == "" {
		text = "Previous"
	}
	icon := chevronLeft
	if direction.RTL() {
		icon = chevronRight
	}
	return step(text, icon, false, disabled)
}

// Next draws the next-page control with its label and chevron, as
// PaginationNext; an empty text uses "Next". Its chevron mirrors in RTL.
func Next(text string) ui.Element {
	return next(text, false)
}

func next(text string, disabled bool) ui.Element {
	if text == "" {
		text = "Next"
	}
	icon := chevronRight
	if direction.RTL() {
		icon = chevronLeft
	}
	return step(text, icon, true, disabled)
}

// step tracks the window width so the label follows the sm breakpoint on resize.
func step(text string, icon *ui.SVG, end, disabled bool) ui.Element {
	title := "Go to previous page"
	if end {
		title = "Go to next page"
	}
	e := btn.Button("", btn.ButtonProps{
		Variant: btn.Ghost, Size: btn.SizeDefault, Disabled: disabled, Title: title,
	})
	if end {
		e.Style(s.PaddingEnd(6))
	} else {
		e.Style(s.PaddingStart(6))
	}
	c := ui.Current()
	e.Children(func() {
		ui.Dynamic(func() {
			showText := c.Size().Get().Width >= 640
			if !end {
				ui.Icon(icon).Style(s.FontSize(16))
			}
			if showText {
				ui.Text(text).Style(s.SingleLine(true))
			}
			if end {
				ui.Icon(icon).Style(s.FontSize(16))
			}
		})
	})
	return e
}

// Ellipsis draws the ellipsis between page links, as PaginationEllipsis: a
// 32 box with the dots, hidden from assistive technology.
func Ellipsis() ui.Element {
	e := ui.Row().Style(s.Width(32), s.Height(32), s.Align(s.Center), s.Justify(s.Center)).AccessHidden(true)
	e.Children(func() {
		ui.Icon(more).Style(s.FontSize(16), s.TextColor(theme.TokensOf().Foreground))
	})
	return e
}

// Pagination draws the pages of count, marking the page (1-based) current,
// and writes the page clicked into page. It composes Root, Content, Item,
// Link, Previous, Next and Ellipsis the way the docs' example does.
func Pagination(page *ui.Signal[int], count int, p Props) ui.Element {
	siblings := p.Siblings
	if siblings <= 0 {
		siblings = 1
	}
	return Root(func() {
		Content(func() {
			ui.Dynamic(func() {
				cur := page.Get()
				Item(func() {
					prev := previous("Previous", cur <= 1)
					prev.OnClick(func() {
						page.Update(func(n int) int { return max(1, n-1) })
					})
				})
				for _, n := range trail(cur, count, siblings) {
					n := n
					Item(func() {
						if n == 0 {
							Ellipsis()
							return
						}
						link := Link(strconv.Itoa(n), LinkProps{Active: n == cur})
						if link.Valid() && n != cur {
							link.OnClick(func() { page.Set(n) })
						}
					})
				}
				Item(func() {
					nxt := next("Next", cur >= count)
					nxt.OnClick(func() {
						page.Update(func(n int) int { return min(count, n+1) })
					})
				})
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
