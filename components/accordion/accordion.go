// Package accordion is the shadcn/ui Accordion for MyGo: a list of collapsible
// sections divided by hairlines, each with its own open flag the caller owns.
package accordion

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Item is one section: its title and the flag that opens it.
type Item struct {
	Title string
	Open  *bool
}

var chevron = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))

// Accordion draws the sections; content builds the panel of section i. As
// shadcn's accordion, it has no box of its own: the sections are divided by a
// hairline below each but the last. Every section opens on its own, as
// shadcn's type="multiple"; use Single for one open at a time.
func Accordion(c *ui.Context, items []Item, content func(i int)) ui.Element {
	return accordion(c, items, content, false)
}

// Single is Accordion with one section open at a time, as shadcn's
// type="single": a click that opens a section closes the others.
func Single(c *ui.Context, items []Item, content func(i int)) ui.Element {
	return accordion(c, items, content, true)
}

func accordion(c *ui.Context, items []Item, content func(i int), single bool) ui.Element {
	tk := theme.TokensOf(c)
	list := ui.Column(c).Shrink(0)
	list.Children(func() {
		for i, it := range items {
			section := ui.Column(c)
			if i < len(items)-1 {
				section.BorderWidth(0, 0, 1, 0).BorderColor(tk.Border)
			}
			i, it := i, it
			section.Children(func() {
				opened := item(c, tk, it, i, content)
				// Close the others on the click that opens this one, not in
				// the content callback: Panel keeps building through the
				// close animation, which would close the section just opened.
				if single && opened && *it.Open {
					for j, other := range items {
						if j != i {
							*other.Open = false
						}
					}
				}
			})
		}
	})
	return list
}

// item draws one section: its trigger row and, while open, its panel. It
// reports whether a click toggled the section in this build pass.
func item(c *ui.Context, tk *theme.Tokens, it Item, i int, content func(i int)) bool {
	parts := ui.CollapsibleBase(c, it.Open)
	// The trigger is shadcn's py-2.5, text-sm font-medium, underlined on hover.
	parts.Trigger.Cursor(ui.CursorPointer).FocusRing(false).PaddingY(10)
	parts.Trigger.Children(func() {
		row := ui.Row(c).Center().Gap(8).FillWidth()
		row.Children(func() {
			label := ui.Text(c, it.Title).SingleLine().Grow(1).FontSize(14).
				FontWeight(500).TextColor(tk.Foreground)
			if parts.Trigger.Hovered() {
				label.Underline()
			}
			ui.Icon(c, chevron).FontSize(16).TextColor(tk.MutedForeground).
				Rotate(180 * parts.Progress())
		})
	})
	parts.Panel(func() {
		ui.Column(c).PaddingBottom(10).Children(func() { content(i) })
	})
	return parts.Trigger.Changed()
}
