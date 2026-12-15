// Package alert is the shadcn/ui Alert for MyGo: an inline callout with a
// title, description and optional leading icon.
package alert

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Variant int

const (
	Default Variant = iota
	Destructive
)

type Props struct {
	// Variant picks the colors: Destructive tints border and text with the
	// destructive color.
	Variant Variant
	// Icon draws a leading 16px SVG aligned with the title.
	Icon *ui.SVG
}

// Alert draws the callout with title and description.
func Alert(c *ui.Context, title, description string, p Props) ui.Element {
	tk := theme.TokensOf(c)
	fg, border := tk.Foreground, tk.Border
	if p.Variant == Destructive {
		fg = tk.Destructive
		border = tk.Destructive.Alpha(0.5)
	}
	e := ui.Row(c).Gap(8).Padding(12, 16).Radius(tk.Radius).
		Border(1, border).Background(tk.Background).Shrink(0)
	e.Children(func() {
		if p.Icon != nil {
			ui.Icon(c, p.Icon).FontSize(16).TextColor(fg)
		}
		ui.Column(c).Gap(2).Grow(1).Children(func() {
			if title != "" {
				ui.Text(c, title).FontSize(14).FontWeight(500).TextColor(fg)
			}
			if description != "" {
				desc := tk.MutedForeground
				if p.Variant == Destructive {
					desc = tk.Destructive.Alpha(0.9)
				}
				ui.Text(c, description).FontSize(14).TextColor(desc)
			}
		})
	})
	return e
}
