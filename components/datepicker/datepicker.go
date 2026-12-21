// Package datepicker is the shadcn/ui Date Picker for MyGo: a button showing
// the chosen day that opens a calendar in a popover.
package datepicker

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/calendar"
	"github.com/mingslife/shadcn-mygo/components/popover"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Props struct {
	// Placeholder shows while no day is chosen.
	Placeholder string
	// Title names the trigger for assistive technology.
	Title string
}

var glyph = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M8 2v4"/><path d="M16 2v4"/><rect width="18" height="18" x="3" y="4" rx="2"/><path d="M3 10h18"/></svg>`))

// Picker shows date (or placeholder) on an outline button, opening a calendar
// below while open is true; choosing a day sets date and closes it.
func Picker(date *ui.Signal[time.Time], open *ui.Signal[bool], p Props) ui.Element {
	tk := theme.TokensOf()
	placeholder := p.Placeholder
	if placeholder == "" {
		placeholder = "Pick a date"
	}
	labelFn := func() string {
		if d := date.Get(); !d.IsZero() {
			return d.Format("January 2, 2006")
		}
		return placeholder
	}

	trigger := ui.ButtonBase().Style(
		s.Height(32), s.MinWidth(224), s.Padding(0, 10, 0, 10), s.Gap(6),
		s.Radius(tk.Radius), s.Align(s.Center), s.Justify(s.Start),
		s.Cursor(s.CursorPointer), s.NoShrink(true),
		s.FontSize(14), s.FontWeight(500),
		s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color {
			if t.Dark {
				return theme.Over(t.Background, t.Input.Alpha(0.3))
			}
			return t.Background
		})),
		s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
		s.BorderWidth(1),
		s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Input })),
		s.Hover(
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color {
				if t.Dark {
					return theme.Over(t.Background, t.Input.Alpha(0.5))
				}
				return t.Muted
			})),
		),
		s.FocusVisible(
			s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring })),
			s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 3, Color: theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring.Alpha(0.5) })}),
		),
	).FocusRing(false)

	if p.Title != "" {
		trigger.Label(p.Title)
	} else {
		trigger.Label(labelFn)
	}
	trigger.Children(func() {
		ui.Icon(glyph).Style(s.FontSize(16))
		ui.Text(labelFn).Style(s.SingleLine(true))
	})

	popover.Popover(trigger, open, popover.Props{}, func() {
		calendar.Calendar(date, calendar.Props{
			OnSelect: func(time.Time) {
				open.Set(false)
			},
		})
	})
	return trigger
}
