// Package badge is the shadcn/ui Badge for MyGo: a small pill labeling
// status or counts.
package badge

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Variant int

const (
	Default Variant = iota
	Secondary
	Destructive
	Outline
)

type Props struct {
	// Variant picks the surface: Default fills with primary, Secondary
	// with a neutral fill, Destructive tints with the destructive color,
	// Outline sits on the page with a border.
	Variant Variant
	// Icon draws a leading SVG at 12px.
	Icon *ui.SVG
}

var transition = ui.ElementTransition{
	Duration: 150 * time.Millisecond,
	Ease:     ui.CubicBezier(0.4, 0, 0.2, 1),
	Colors:   true,
}

// Badge draws a pill with label.
func Badge(c *ui.Context, label string, p Props) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Row(c).Height(20).Center().Gap(4).PaddingX(8).
		Radius(999).FontSize(12).FontWeight(500).Shrink(0).
		Border(1, ui.Transparent).Transition(transition)

	switch p.Variant {
	case Secondary:
		e.Background(tk.Secondary).TextColor(tk.SecondaryForeground)
	case Destructive:
		bg := theme.Over(tk.Background, tk.Destructive.Alpha(0.1))
		if tk.Dark {
			bg = theme.Over(tk.Background, tk.Destructive.Alpha(0.2))
		}
		e.Background(bg).TextColor(tk.Destructive)
	case Outline:
		e.Border(1, tk.Border).TextColor(tk.Foreground)
	default:
		e.Background(tk.Primary).TextColor(tk.PrimaryForeground)
	}

	e.Children(func() {
		if p.Icon != nil {
			ui.Icon(c, p.Icon).FontSize(12)
		}
		if label != "" {
			ui.Text(c, label).SingleLine()
		}
	})
	return e
}
