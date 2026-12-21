// Package plan is the shadcn/ui AI Elements Plan component for MyGo:
// a collapsible execution plan card with header, steps, and footer.
package plan

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/badge"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Props struct {
	Title       string
	Description string
	Streaming   bool
}

var chevronIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))

// Plan renders a collapsible plan card.
func Plan(open *ui.Signal[bool], p Props, content func(), footer ...func()) ui.Element {
	if open == nil {
		open = ui.NewSignal(true)
	}
	tk := theme.TokensOf()
	e := ui.Column().Style(
		s.Width(s.Fill), s.Radius(tk.Radius+2), s.BorderWidth(1),
		s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
		s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Card })),
	)
	e.Children(func() {
		hdr := ui.Row().Style(
			s.Padding(14, 16), s.Align(s.Center), s.Gap(8), s.Width(s.Fill),
			s.Cursor(s.CursorPointer),
		).FocusRing(false)
		hdr.Children(func() {
			ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Text(p.Title).Style(
						s.FontSize(15), s.FontWeight(600),
						s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
					)
					if p.Streaming {
						badge.Badge("Streaming", badge.Props{Variant: badge.Secondary})
					}
				})
				if p.Description != "" {
					ui.Text(p.Description).Style(
						s.FontSize(13),
						s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
					)
				}
			})
			ui.Icon(chevronIcon).Style(
				s.FontSize(16), s.NoShrink(true),
				s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
				ui.LivePose(func() s.Transform {
					if open.Get() {
						return s.Transform{Rotate: 180}
					}
					return s.Transform{}
				}),
			)
		})
		hdr.OnClick(func() { open.Set(!open.Peek()) })

		ui.Show(open, func() {
			body := ui.Column().Style(
				s.Gap(8), s.Padding(0, 16, 16, 16), s.Width(s.Fill),
			)
			body.Children(content)
			for _, fn := range footer {
				if fn != nil {
					foot := ui.Row().Style(
						s.Padding(12, 16), s.Gap(8), s.Justify(s.End), s.Width(s.Fill),
						s.BorderWidth(1, 0, 0, 0),
						s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
					)
					foot.Children(fn)
				}
			}
		})
	})
	return e
}
