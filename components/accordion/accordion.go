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
}

var chevron = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))

var chevronMotion = ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)}

// Accordion draws the sections; content builds the panel of section i.
func Accordion(items []Item, content func(i int)) ui.Element {
	return accordion(items, content, false)
}

// Single is Accordion with one section open at a time, as shadcn's
// type="single": a click that opens a section closes the others.
func Single(items []Item, content func(i int)) ui.Element {
	return accordion(items, content, true)
}

func accordion(items []Item, content func(i int), single bool) ui.Element {
	list := ui.Column().Style(s.NoShrink(true))
	list.Children(func() {
		for i, it := range items {
			i, it := i, it
			var secAttrs []s.Attr
			if i < len(items)-1 {
				secAttrs = append(secAttrs, s.BorderWidth(0, 0, 1, 0), s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })))
			}
			section := ui.Column().Style(secAttrs...)
			section.Children(func() {
				parts := ui.CollapsibleBase(it.Open)
				hovered := ui.NewSignal(false)
				rot := ui.AnimateTo(func() float32 {
					if it.Open.Get() {
						return 180
					}
					return 0
				}, chevronMotion)
				parts.Trigger.Style(s.Cursor(s.CursorPointer), s.Padding(10, 0)).FocusRing(false)
				parts.Trigger.OnHover(hovered.Set)
				if single {
					parts.Trigger.OnChange(func() {
						if it.Open.Peek() {
							for j, other := range items {
								if j != i {
									other.Open.Set(false)
								}
							}
						}
					})
				}
				parts.Trigger.Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(8), s.Width(s.Fill)).Children(func() {
						ui.Text(it.Title).Style(
							s.SingleLine(true),
							s.Grow(1),
							s.FontSize(14),
							s.FontWeight(500),
							s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
							s.Underline(hovered),
						)
						ui.Icon(chevron).Style(
							s.FontSize(16),
							s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
							ui.LivePose(func() s.Transform { return s.Transform{Rotate: rot.Get()} }),
						)
					})
				})
				parts.Panel(func(panel ui.Element) {
					panel.Children(func() {
						ui.Column().Style(s.Padding(0, 0, 10, 0)).Children(func() { content(i) })
					})
				})
			})
		}
	})
	return list
}
