// Package sources is the shadcn/ui AI Elements Sources component for MyGo:
// a collapsible list of cited links referenced by a response.
package sources

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Source struct {
	Title string
	URL   string
}

var (
	bookIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 19.5v-15A2.5 2.5 0 0 1 6.5 2H19a1 1 0 0 1 1 1v18a1 1 0 0 1-1 1H6.5a1 1 0 0 1 0-5H20"/></svg>`))
	chevronIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
)

// Sources draws a collapsible source list with count trigger.
func Sources(open *ui.Signal[bool], items []Source, onSelect ...func(Source)) ui.Element {
	if open == nil {
		open = ui.NewSignal(false)
	}
	e := ui.Column().Style(s.Gap(6), s.Width(s.Fill))
	e.Children(func() {
		label := "Used " + strconv.Itoa(len(items)) + " sources"
		if len(items) == 1 {
			label = "Used 1 source"
		}
		trigger := ui.Row().Style(
			s.Align(s.Center), s.Gap(6), s.Cursor(s.CursorPointer),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Primary })),
		).FocusRing(false)
		trigger.Children(func() {
			ui.Text(label).Style(s.FontSize(13), s.FontWeight(500), s.SingleLine(true))
			ui.Icon(chevronIcon).Style(
				s.FontSize(13),
				ui.LivePose(func() s.Transform {
					if open.Get() {
						return s.Transform{Rotate: 90}
					}
					return s.Transform{}
				}),
			)
		})
		trigger.OnClick(func() { open.Set(!open.Peek()) })

		ui.Show(open, func() {
			ui.Column().Style(s.Gap(6), s.PaddingStart(4)).Children(func() {
				for _, item := range items {
					item := item
					row := ui.Row().Style(
						s.Align(s.Center), s.Gap(6), s.Cursor(s.CursorPointer),
						s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Primary })),
					)
					row.Children(func() {
						ui.Icon(bookIcon).Style(s.FontSize(13), s.NoShrink(true))
						title := item.Title
						if title == "" {
							title = item.URL
						}
						ui.Text(title).Style(s.FontSize(13), s.FontWeight(500), s.SingleLine(true))
						if item.URL != "" && item.Title != "" {
							ui.Text(item.URL).Style(
								s.FontSize(12), s.SingleLine(true),
								s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
							)
						}
					})
					row.OnClick(func() {
						for _, fn := range onSelect {
							if fn != nil {
								fn(item)
							}
						}
					})
				}
			})
		})
	})
	return e
}
