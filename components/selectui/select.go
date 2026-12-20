// Package selectui is the shadcn/ui Select for MyGo: a trigger opening a
// popup of options that choose *selected. (Named selectui because select
// is a Go keyword.)
package selectui

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Props struct {
	// Options lists the choices in order.
	Options []string
	// Labels, parallel to Options, adds a muted trailing label to each
	// choice in the popup, as "$ US Dollar"; the trigger keeps the option.
	Labels []string
	// Placeholder shows when *selected is empty.
	Placeholder string
	// Width sets the trigger width; 0 fits the content, at least 160.
	Width float32
	// Disabled fades the trigger and stops it responding.
	Disabled bool
	// Title names the select for assistive technology.
	Title string
}

var chevron = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))

// Select draws the trigger and popup choosing *selected.
func Select(c *ui.Context, selected *string, p Props) ui.Element {
	tk := theme.TokensOf(c)
	sel := ui.SelectBase(c, selected)

	trigger := sel.Trigger.Height(32).PaddingX(10).Gap(6).
		Radius(tk.Radius).Border(1, tk.Input).
		Cursor(ui.CursorPointer).FocusRing(false).FontSize(14)
	if p.Width > 0 {
		trigger.Width(p.Width)
	} else {
		trigger.MinWidth(160)
	}
	if p.Title != "" {
		trigger.Label(p.Title)
	}
	bg := ui.Transparent
	if tk.Dark {
		bg = theme.Over(tk.Background, tk.Input.Alpha(0.3))
		if trigger.Hovered() {
			bg = theme.Over(tk.Background, tk.Input.Alpha(0.5))
		}
	}
	if p.Disabled {
		trigger.Disabled(true).Opacity(0.5)
	}
	trigger.Background(bg)
	if !p.Disabled && trigger.FocusVisible() {
		trigger.Border(1, tk.Ring).Shadow(0, 0, 0, 3, tk.Ring.Alpha(0.5))
	}
	trigger.Children(func() {
		label, fg := *selected, tk.Foreground
		if label == "" {
			label, fg = p.Placeholder, tk.MutedForeground
		}
		ui.Text(c, label).SingleLine().Grow(1).TextColor(fg)
		ui.Icon(c, chevron).FontSize(16).TextColor(tk.MutedForeground)
	})

	sel.Popup(func(panel ui.Element) {
		panel.Padding(4).Radius(tk.Radius-2).Clip().
			Background(tk.Background).Border(1, tk.Border).
			Shadow(0, 4, 6, -1, ui.RGBA(0, 0, 0, 0.1)).
			Shadow(0, 2, 4, -2, ui.RGBA(0, 0, 0, 0.1))
		panel.Children(func() {
			// A long list scrolls within the panel, as shadcn's
			// max-h-(--available-height) overflow-y-auto.
			list := ui.Scroll(c).Gap(2).MinWidth(136).MaxHeight(280)
			list.Children(func() {
				for i, opt := range p.Options {
					item := sel.Item(opt).Padding(6, 8).Radius(tk.Radius - 4).
						Cursor(ui.CursorPointer)
					fg := tk.Foreground
					if item.Highlighted() {
						item.Background(tk.Accent)
						fg = tk.AccentForeground
					}
					item.Children(func() {
						ui.Row(c).Gap(4).Center().Children(func() {
							ui.Text(c, opt).SingleLine().FontSize(14).TextColor(fg)
							if i < len(p.Labels) && p.Labels[i] != "" {
								ui.Text(c, p.Labels[i]).SingleLine().FontSize(14).TextColor(tk.MutedForeground)
							}
						})
					})
				}
			})
		})
	})
	return trigger
}
