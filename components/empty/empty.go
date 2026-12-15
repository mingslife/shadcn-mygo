// Package empty is the shadcn/ui Empty for MyGo: a dashed bordered box for
// a list with nothing in it.
package empty

import (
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
func Empty(c *ui.Context, p Props, content func()) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Column(c).Center().Gap(16).Padding(24).Radius(tk.Radius + 2).
		BorderWidth(1).BorderStyle(ui.BorderDashed).BorderColor(tk.Border).
		Shrink(0)
	e.Children(func() {
		ui.Column(c).Center().Gap(8).Children(func() {
			if p.Icon != nil {
				ui.Icon(c, p.Icon).FontSize(32).TextColor(tk.MutedForeground)
			}
			if p.Title != "" {
				ui.Text(c, p.Title).FontSize(18).FontWeight(500).TextColor(tk.Foreground)
			}
			if p.Description != "" {
				ui.Text(c, p.Description).FontSize(14).TextColor(tk.MutedForeground)
			}
		})
		if content != nil {
			ui.Row(c).Gap(8).Center().Children(content)
		}
	})
	return e
}
