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
	// Icon draws a leading 16px SVG at the title's line, as shadcn's
	// translate-y-0.5.
	Icon *ui.SVG
	// Action builds an action element (e.g. a Button) at the callout's top
	// trailing corner, as AlertAction; the text keeps clear of it.
	Action func()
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
		Border(1, border).Background(tk.Background).TextColor(fg).Shrink(0)
	e.Children(func() {
		if p.Icon != nil {
			// At the top with the title, not centered on the whole callout.
			// Icon and title inherit the callout's TextColor, so restyling the
			// returned element recolors them, as shadcn's text-current.
			ui.Icon(c, p.Icon).FontSize(16).AlignSelf(ui.Start).Padding(2, 0, 0, 0)
		}
		text := ui.Column(c).Gap(2).Grow(1)
		if p.Action != nil {
			// The action sits at top right as AlertAction; keep the text's
			// trailing edge clear of it (shadcn's pr-18).
			text.Padding(0, 62, 0, 0)
		}
		text.Children(func() {
			if title != "" {
				ui.Text(c, title).FontSize(14).FontWeight(500)
			}
			if description != "" {
				desc := tk.MutedForeground
				if p.Variant == Destructive {
					desc = tk.Destructive.Alpha(0.9)
				}
				ui.Text(c, description).FontSize(14).TextColor(desc)
			}
		})
		if p.Action != nil {
			ui.Row(c).Absolute().Top(8).Right(8).Children(p.Action)
		}
	})
	return e
}
