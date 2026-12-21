// Package empty is the shadcn/ui Empty for MyGo: a dashed bordered box for
// a list with nothing in it.
package empty

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Props struct {
	// Icon draws a muted 32px glyph above the title.
	Icon *ui.SVG
	// Title names the empty state; empty skips it.
	Title string
	// Description explains what to do next.
	Description string
}

// Empty draws the empty state, with an optional action row in content.
func Empty(p Props, content func()) ui.Element {
	tk := theme.TokensOf()
	e := ui.Column().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(16), s.Padding(24), s.Radius(tk.Radius+2), s.BorderWidth(1), s.BorderStyle(s.Dashed), s.BorderColor(tk.Border), s.NoShrink(true))
	e.Children(func() {
		ui.Column().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
			if p.Icon != nil {
				ui.Icon(p.Icon).Style(s.FontSize(32), s.TextColor(tk.MutedForeground))
			}
			if p.Title != "" {
				ui.Text(p.Title).Style(s.FontSize(18), s.FontWeight(500), s.TextColor(tk.Foreground))
			}
			if p.Description != "" {
				ui.Text(p.Description).Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
			}
		})
		if content != nil {
			ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Justify(s.Center)).Children(content)
		}
	})
	return e
}
