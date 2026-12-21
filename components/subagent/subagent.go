// Package subagent is the shadcn/ui AI Elements Subagent component for MyGo:
// a collapsible card showing a delegated subagent role, status, and output.
package subagent

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/badge"
	"github.com/mingslife/shadcn-mygo/components/spinner"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Status int

const (
	Running Status = iota
	Done
	Error
)

type Props struct {
	Name        string
	Description string
	Status      Status
}

var (
	botIcon     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 8V4H8"/><rect width="16" height="12" x="4" y="8" rx="2"/><path d="M2 14h2"/><path d="M20 14h2"/><path d="M15 13v2"/><path d="M9 13v2"/></svg>`))
	chevronIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
)

// Subagent renders a collapsible subagent execution card.
func Subagent(open *ui.Signal[bool], p Props, content func()) ui.Element {
	if open == nil {
		open = ui.NewSignal(false)
	}
	tk := theme.TokensOf()
	e := ui.Column().Style(
		s.Width(s.Fill), s.Radius(tk.Radius), s.BorderWidth(1),
		s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
		s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Card })),
	)
	e.Children(func() {
		hdr := ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Padding(10, 12), s.Width(s.Fill), s.Cursor(s.CursorPointer)).FocusRing(false)
		hdr.Children(func() {
			if p.Status == Running {
				spinner.Spinner().Style(s.FontSize(14))
			} else {
				ui.Icon(botIcon).Style(s.FontSize(15), s.NoShrink(true), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })))
			}
			ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text(p.Name).Style(s.FontSize(13), s.FontWeight(600), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })))
				if p.Description != "" {
					ui.Text(p.Description).Style(s.FontSize(12), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })))
				}
			})
			switch p.Status {
			case Running:
				badge.Badge("Running", badge.Props{Variant: badge.Secondary})
			case Error:
				badge.Badge("Error", badge.Props{Variant: badge.Destructive})
			default:
				badge.Badge("Done", badge.Props{Variant: badge.Outline})
			}
			ui.Icon(chevronIcon).Style(
				s.FontSize(14), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
				ui.LivePose(func() s.Transform {
					if open.Get() {
						return s.Transform{Rotate: 90}
					}
					return s.Transform{}
				}),
			)
		})
		hdr.OnClick(func() { open.Set(!open.Peek()) })

		ui.Show(open, func() {
			body := ui.Column().Style(
				s.Gap(6), s.Padding(10, 12), s.Width(s.Fill),
				s.BorderWidth(1, 0, 0, 0),
				s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
			)
			body.Children(content)
		})
	})
	return e
}
