// Package selectui is the shadcn/ui Select for MyGo: a trigger opening a
// popup of options that choose selected. (Named selectui because select
// is a Go keyword.)
package selectui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Props struct {
	// Options lists the choices in order.
	Options []string
	// Labels, parallel to Options, adds a muted trailing label to each
	// choice in the popup, as "$ US Dollar"; the trigger keeps the option.
	Labels []string
	// Placeholder shows when selected is empty.
	Placeholder string
	// Width sets the trigger width; 0 fits the content, at least 160.
	Width float32
	// Disabled fades the trigger and stops it responding.
	Disabled bool
	// Title names the select for assistive technology.
	Title string
}

var chevron = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))

// Select draws the trigger and popup choosing selected.
func Select(selected *ui.Signal[string], p Props) ui.Element {
	tk := theme.TokensOf()
	sel := ui.SelectBase(selected)

	attrs := []s.Attr{
		s.Height(32), s.Padding(0, 10, 0, 10), s.Gap(6),
		s.Radius(tk.Radius), s.BorderWidth(1),
		s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Input })),
		s.Cursor(s.CursorPointer), s.FontSize(14),
		s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color {
			if t.Dark {
				return theme.Over(t.Background, t.Input.Alpha(0.3))
			}
			return s.Transparent
		})),
		s.Hover(s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color {
			if t.Dark {
				return theme.Over(t.Background, t.Input.Alpha(0.5))
			}
			return s.Transparent
		}))),
	}
	if p.Width > 0 {
		attrs = append(attrs, s.Width(p.Width))
	} else {
		attrs = append(attrs, s.MinWidth(160))
	}
	if p.Disabled {
		attrs = append(attrs, s.Opacity(0.5))
	} else {
		attrs = append(attrs, s.FocusVisible(
			s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring })),
			s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 3, Color: theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring.Alpha(0.5) })}),
		))
	}

	trigger := sel.Trigger.Style(attrs...).FocusRing(false)
	if p.Title != "" {
		trigger.Label(p.Title)
	}
	if p.Disabled {
		trigger.Disabled(true)
	}
	trigger.Children(func() {
		ui.Text(func() string {
			if v := selected.Get(); v != "" {
				return v
			}
			return p.Placeholder
		}).Style(
			s.SingleLine(true), s.Grow(1),
			s.TextColor(func() s.Color {
				if selected.Get() == "" {
					return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })
				}
				return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })
			}),
		)
		ui.Icon(chevron).Style(
			s.FontSize(16),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
		)
	})

	sel.Popup(func(panel ui.Element) {
		panel.Style(
			s.Padding(4), s.Radius(tk.Radius-2), s.Overflow(s.Clip),
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Background })),
			s.BorderWidth(1),
			s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
			s.Shadow(
				s.BoxShadow{X: 0, Y: 4, Blur: 6, Spread: -1, Color: s.RGBA(0, 0, 0, 0.1)},
				s.BoxShadow{X: 0, Y: 2, Blur: 4, Spread: -2, Color: s.RGBA(0, 0, 0, 0.1)},
			),
		)
		panel.Children(func() {
			// A long list scrolls within the panel, as shadcn's
			// max-h-(--available-height) overflow-y-auto.
			list := ui.ScrollView().Style(s.Gap(2), s.MinWidth(136), s.MaxHeight(280))
			list.Children(func() {
				for i, opt := range p.Options {
					i, opt := i, opt
					item := sel.Item(opt).Label(opt).Style(
						s.Padding(6, 8), s.Radius(tk.Radius-4), s.Cursor(s.CursorPointer),
						s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
						s.Focused(
							s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Accent })),
							s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.AccentForeground })),
						),
					)
					item.Children(func() {
						ui.Row().Style(s.Gap(4), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
							ui.Text(opt).Style(s.SingleLine(true), s.FontSize(14))
							if i < len(p.Labels) && p.Labels[i] != "" {
								ui.Text(p.Labels[i]).Style(
									s.SingleLine(true), s.FontSize(14),
									s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
								)
							}
						})
					})
				}
			})
		})
	})
	return trigger
}
