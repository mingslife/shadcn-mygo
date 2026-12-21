// Package pagination is the shadcn/ui Pagination for MyGo: page numbers with
// Previous and Next either side, and an ellipsis where the trail is long.
package pagination

import (
	"strconv"

	s "github.com/egoist/mygo/style"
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
// writes the page clicked into page.
func Pagination(page *ui.Signal[int], count int, p Props) ui.Element {
	siblings := p.Siblings
	if siblings <= 0 {
		siblings = 1
	}
	e := ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(2)).Role(ui.RoleNavigation)
	e.Label("Pagination")
	e.Children(func() {
		ui.Dynamic(func() {
			cur := page.Get()
			// Previous and Next take the place of a number, as shadcn's, and go
			// quiet at either end of the trail.
			btn.Button("Previous", btn.ButtonProps{
				Variant: btn.Ghost, Size: btn.SizeSM, Icon: chevronLeft,
				Disabled: cur <= 1,
			}).OnClick(func() {
				if p := page.Peek(); p > 1 {
					page.Set(p - 1)
				}
			})

			for _, n := range trail(cur, count, siblings) {
				n := n
				if n == 0 {
					ui.Row().Style(s.Width(32), s.Height(32), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Icon(more).Style(
							s.FontSize(16),
							s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
						)
					})
					continue
				}
				if n == cur {
					// The current page is outlined, as aria-current="page".
					btn.Button(strconv.Itoa(n), btn.ButtonProps{
						Variant: btn.Outline, Size: btn.SizeIconSM,
					})
					continue
				}
				btn.Button(strconv.Itoa(n), btn.ButtonProps{
					Variant: btn.Ghost, Size: btn.SizeIconSM,
				}).OnClick(func() {
					page.Set(n)
				})
			}

			btn.Button("Next", btn.ButtonProps{
				Variant: btn.Ghost, Size: btn.SizeSM, Icon: chevronRight,
				Disabled: cur >= count,
			}).OnClick(func() {
				if p := page.Peek(); p < count {
					page.Set(p + 1)
				}
			})
		})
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
