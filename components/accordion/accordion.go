// Package accordion is the shadcn/ui Accordion for MyGo: a list of collapsible
// sections divided by hairlines, each with its own open signal the caller owns.
package accordion

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Item is one section: its title and the signal that opens it.
type Item struct {
	Title string
	Open  *ui.Signal[bool]
	// Disabled prevents the section from opening: its trigger takes no
	// input or focus, reads as disabled and dims as shadcn's disabled item.
	Disabled bool
}

var chevron = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))

var chevronMotion = ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)}

// Accordion draws the sections; content builds the panel of section i. As
// shadcn's accordion, it has no box of its own: the sections are divided by a
// hairline below each but the last. Every section opens on its own, as
// shadcn's type="multiple"; use Single for one open at a time.
func Accordion(items []Item, content func(i int)) ui.Element {
	return accordion(items, content, false)
}

// Single is Accordion with one section open at a time, as shadcn's
// type="single": a click that opens a section closes the others.
func Single(items []Item, content func(i int)) ui.Element {
	return accordion(items, content, true)
}

func accordion(items []Item, content func(i int), single bool) ui.Element {
	tk := theme.TokensOf()
	list := ui.Column().Style(s.NoShrink(true))
	list.Children(func() {
		for i, it := range items {
			i, it := i, it
			attrs := []s.Attr{}
			if i < len(items)-1 {
				attrs = append(attrs, s.BorderWidth(0, 0, 1, 0), s.BorderColor(tk.Border))
			}
			section := ui.Column().Style(attrs...)
			section.Children(func() {
				item(tk, it, i, content, single, items)
			})
		}
	})
	return list
}

// item draws one section: its trigger row and, while open, its panel.
func item(tk *theme.Tokens, it Item, i int, content func(i int), single bool, items []Item) {
	if single {
		ui.Watch(it.Open.Get, func(open, _ bool) {
			if !open {
				return
			}
			for j, other := range items {
				if j != i {
					other.Open.Set(false)
				}
			}
		})
	}
	parts := ui.CollapsibleBase(it.Open)
	if it.Disabled {
		parts.Trigger.Disabled(true)
	}
	// The trigger is shadcn's py-2.5, text-sm font-medium, underlined on hover.
	parts.Trigger.Style(
		s.Padding(10, 0, 10, 0),
		s.Cursor(s.CursorPointer),
		s.Radius(tk.Radius),
		s.FocusVisible(s.BorderColor(tk.Ring), s.BorderWidth(1), s.Shadow(s.BoxShadow{Spread: 3, Color: tk.Ring.Alpha(0.5)})),
	).FocusRing(false).Group()
	parts.Trigger.Children(func() {
		row := ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(8), s.Width(s.Fill))
		row.Children(func() {
			text := ui.Text(it.Title).Style(
				s.SingleLine(true), s.Grow(1), s.FontSize(14), s.FontWeight(500),
				s.TextColor(tk.Foreground))
			if !it.Disabled {
				text.Style(s.GroupHover(s.Underline(true)))
			}
			rotate := ui.AnimateTo(func() float32 {
				if it.Open.Get() {
					return 180
				}
				return 0
			}, chevronMotion)
			ui.Icon(chevron).Style(
				s.FontSize(16), s.TextColor(tk.MutedForeground),
				s.Rotate(rotate.Get),
			)
		})
	})
	parts.Panel(func(panel ui.Element) {
		panel.Style(s.Padding(0, 0, 10, 0)).Children(func() { content(i) })
	})
}
