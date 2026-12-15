// Package pagination is the shadcn/ui Pagination for MyGo: page numbers with
// Previous and Next either side, and an ellipsis where the trail is long.
package pagination

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	btn "github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Props configures the control.
type Props struct {
	// Siblings is how many pages show either side of the current one; 0 uses 1.
	Siblings int
}

var (
	chevronLeft  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m15 18-6-6 6-6"/></svg>`))
	chevronRight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
	more         = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/><circle cx="5" cy="12" r="1"/></svg>`))
)

// Pagination draws the pages of count, marking page (1-based) current, and
// writes the page clicked into *page.
func Pagination(c *ui.Context, page *int, count int, p Props) ui.Element {
	siblings := p.Siblings
	if siblings <= 0 {
		siblings = 1
	}
	e := ui.Row(c).Center().Gap(2).Role(ui.RoleNavigation)
	e.Label("Pagination")
	e.Children(func() {
		// Previous and Next take the place of a number, as shadcn's, and go
		// quiet at either end of the trail.
		if btn.Button(c, "Previous", btn.ButtonProps{
			Variant: btn.Ghost, Size: btn.SizeSM, Icon: chevronLeft,
			Disabled: *page <= 1,
		}).Clicked() {
			*page--
		}

		for _, n := range trail(*page, count, siblings) {
			if n == 0 {
				ui.Row(c).Size(32, 32).Center().Children(func() {
					ui.Icon(c, more).FontSize(16).TextColor(theme.TokensOf(c).Foreground)
				})
				continue
			}
			if n == *page {
				// The current page is outlined, as aria-current="page".
				btn.Button(c, strconv.Itoa(n), btn.ButtonProps{
					Variant: btn.Outline, Size: btn.SizeIconSM,
				})
				continue
			}
			if btn.Button(c, strconv.Itoa(n), btn.ButtonProps{
				Variant: btn.Ghost, Size: btn.SizeIconSM,
			}).Clicked() {
				*page = n
			}
		}

		if btn.Button(c, "Next", btn.ButtonProps{
			Variant: btn.Ghost, Size: btn.SizeSM, Icon: chevronRight,
			Disabled: *page >= count,
		}).Clicked() {
			*page++
		}
	})
	return e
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
