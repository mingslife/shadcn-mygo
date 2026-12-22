// Package alert is the shadcn/ui Alert for MyGo: an inline callout with a
// title, description and optional leading icon.
package alert

import (
	s "github.com/egoist/mygo/style"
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
func Alert(title, description string, p Props) ui.Element {
	tk := theme.TokensOf()
	fg, border := tk.Foreground, tk.Border
	if p.Variant == Destructive {
		fg = tk.Destructive
		border = tk.Destructive.Alpha(0.5)
	}
	e := ui.Row().Style(s.Gap(8), s.Padding(12, 16), s.Radius(tk.Radius), s.BorderWidth(1), s.BorderColor(border), s.Background(tk.Background), s.TextColor(fg), s.NoShrink(true))
	e.Children(func() {
		if p.Icon != nil {
			// At the top with the title, not centered on the whole callout.
			// Icon and title inherit the callout's TextColor, so restyling the
			// returned element recolors them, as shadcn's text-current.
			ui.Icon(p.Icon).Style(s.FontSize(16), s.AlignSelf(s.Start), s.Padding(2, 0, 0, 0))
		}
		text := ui.Column().Style(s.Gap(2), s.Grow(1))
		if p.Action != nil {
			// The action sits at top right as AlertAction; keep the text's
			// trailing edge clear of it (shadcn's pr-18).
			text.Style(s.Padding(0, 62, 0, 0))
		}
		text.Children(func() {
			if title != "" {
				ui.Text(title).Style(s.FontSize(14), s.FontWeight(500))
			}
			if description != "" {
				desc := tk.MutedForeground
				if p.Variant == Destructive {
					desc = tk.Destructive.Alpha(0.9)
				}
				ui.Text(description).Style(s.FontSize(14), s.TextColor(desc))
			}
		})
		if p.Action != nil {
			ui.Row().Style(s.Position(s.Absolute), s.Top(8), s.Right(8)).Children(p.Action)
		}
	})
	return e
}
