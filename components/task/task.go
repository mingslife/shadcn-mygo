// Package task is the shadcn/ui AI Elements Task component for MyGo:
// a collapsible task group displaying steps and referenced file chips.
package task

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	searchIcon  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>`))
	chevronIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
)

// Task renders a collapsible task block.
func Task(open *ui.Signal[bool], title string, content func()) ui.Element {
	if open == nil {
		open = ui.NewSignal(true)
	}
	e := ui.Column().Style(s.Gap(6), s.Width(s.Fill))
	e.Children(func() {
		trigger := ui.Row().Style(
			s.Align(s.Center), s.Gap(6), s.Cursor(s.CursorPointer),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
			s.Hover(s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground }))),
		).FocusRing(false)
		trigger.Children(func() {
			ui.Icon(searchIcon).Style(s.FontSize(14), s.NoShrink(true))
			ui.Text(title).Style(s.FontSize(13), s.FontWeight(500), s.SingleLine(true))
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
			body := ui.Column().Style(
				s.Gap(6), s.MarginStart(7), s.PaddingStart(12), s.Width(s.Fill),
				s.BorderWidth(0, 0, 0, 1),
				s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
			)
			body.Children(content)
		})
	})
	return e
}

// Item draws a single task step line with optional inline file badges.
func Item(text string, files ...string) ui.Element {
	e := ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Wrap(true))
	e.Children(func() {
		ui.Text(text).Style(
			s.FontSize(13),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
		)
		for _, f := range files {
			File(f)
		}
	})
	return e
}

// File renders a compact inline file chip.
func File(name string) ui.Element {
	e := ui.Row().Style(
		s.Padding(2, 6), s.Radius(4), s.BorderWidth(1),
		s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
		s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Secondary })),
	)
	e.Children(func() {
		ui.Text(name).Style(
			s.FontSize(12), s.SingleLine(true),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
		)
	})
	return e
}
