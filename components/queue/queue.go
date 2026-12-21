// Package queue is the shadcn/ui AI Elements Queue component for MyGo:
// a grouped todo/task queue panel with collapsible sections.
package queue

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

var chevronIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))

// Queue wraps queue sections inside a bordered container.
func Queue(content func()) ui.Element {
	tk := theme.TokensOf()
	e := ui.Column().Style(
		s.Gap(8), s.Padding(12), s.Width(s.Fill),
		s.Radius(tk.Radius+2), s.BorderWidth(1),
		s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
		s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Background })),
	)
	e.Children(content)
	return e
}

// Section renders a collapsible section with title and item count.
func Section(open *ui.Signal[bool], label string, count int, content func()) ui.Element {
	if open == nil {
		open = ui.NewSignal(true)
	}
	e := ui.Column().Style(s.Gap(6), s.Width(s.Fill))
	e.Children(func() {
		hdr := ui.Row().Style(
			s.Align(s.Center), s.Gap(6), s.Padding(4, 6), s.Radius(6),
			s.Cursor(s.CursorPointer), s.Width(s.Fill),
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted.Alpha(0.5) })),
		).FocusRing(false)
		hdr.Children(func() {
			ui.Icon(chevronIcon).Style(
				s.FontSize(13),
				s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
				ui.LivePose(func() s.Transform {
					if open.Get() {
						return s.Transform{Rotate: 90}
					}
					return s.Transform{}
				}),
			)
			ui.Text(label+" ("+strconv.Itoa(count)+")").Style(
				s.FontSize(13), s.FontWeight(500), s.SingleLine(true),
				s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
			)
		})
		hdr.OnClick(func() { open.Set(!open.Peek()) })
		ui.Show(open, func() {
			ui.Column().Style(s.Gap(4), s.Width(s.Fill)).Children(content)
		})
	})
	return e
}

// Item draws a single queued item with completion dot, title, and description.
func Item(title, description string, completed bool, actions ...func()) ui.Element {
	e := ui.Row().Style(
		s.Align(s.Center), s.Gap(8), s.Padding(6, 8), s.Radius(6), s.Width(s.Fill),
		s.Hover(s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted.Alpha(0.6) }))),
	)
	e.Children(func() {
		dotColor := theme.Adaptive(func(t *theme.Tokens) s.Color {
			if completed {
				return t.Primary
			}
			return t.MutedForeground
		})
		ui.Box().Style(s.Width(8), s.Height(8), s.Radius(999), s.NoShrink(true), s.Background(dotColor))
		ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
			fg := theme.Adaptive(func(t *theme.Tokens) s.Color {
				if completed {
					return t.MutedForeground
				}
				return t.Foreground
			})
			ui.Text(title).Style(s.FontSize(13), s.TextColor(fg))
			if description != "" {
				ui.Text(description).Style(
					s.FontSize(12),
					s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
				)
			}
		})
		for _, fn := range actions {
			if fn != nil {
				fn()
			}
		}
	})
	return e
}
