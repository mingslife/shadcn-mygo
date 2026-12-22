// Package badge is the shadcn/ui Badge for MyGo: a small pill labeling
// status or counts, with icons or a spinner at either end.
package badge

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/spinner"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Variant int

const (
	Default Variant = iota
	Secondary
	Destructive
	Outline
	Ghost
	Link
)

type Props struct {
	// Variant picks the surface: Default fills with primary, Secondary
	// with a neutral fill, Destructive tints with the destructive color,
	// Outline sits on the page with a border, Ghost rests transparent
	// until hovered, Link reads as a primary-colored link.
	Variant Variant
	// Icon draws a 12px SVG; IconEnd places it after the label, as
	// data-icon="inline-end" (the default is inline-start).
	Icon    *ui.SVG
	IconEnd bool
	// Spinner draws a 12px spinner; SpinnerEnd places it after the label.
	Spinner    bool
	SpinnerEnd bool
	// Color and TextColor override the variant surface, as custom classes
	// like bg-green-50 text-green-700 do. The zero colors keep the variant.
	Color     ui.Color
	TextColor ui.Color
	// Href opens the url when the badge is clicked, as render={<a>}.
	Href string
}

var transition = ui.ElementTransition{
	Duration: 150 * time.Millisecond,
	Ease:     ui.CubicBezier(0.4, 0, 0.2, 1),
	Colors:   true,
}

// Badge draws a pill with label.
func Badge(c *ui.Context, label string, p Props) ui.Element {
	tk := theme.TokensOf(c)
	start := (p.Icon != nil && !p.IconEnd) || (p.Spinner && !p.SpinnerEnd)
	end := (p.Icon != nil && p.IconEnd) || (p.Spinner && p.SpinnerEnd)
	pl, pr := float32(8), float32(8)
	if start {
		pl = 4
	}
	if end {
		pr = 4
	}
	e := ui.Row(c).Height(20).Center().Gap(4).Padding(2, pr, 2, pl).
		Radius(999).FontSize(12).FontWeight(500).Shrink(0).
		Border(1, ui.Transparent).Transition(transition)

	fg := tk.Foreground
	hovered := e.Hovered()
	switch p.Variant {
	case Secondary:
		e.Background(tk.Secondary)
		fg = tk.SecondaryForeground
		if p.Href != "" && hovered {
			e.Background(tk.Secondary.Alpha(0.8))
		}
	case Destructive:
		a := float32(0.1)
		if tk.Dark {
			a = 0.2
		}
		e.Background(theme.Over(tk.Background, tk.Destructive.Alpha(a)))
		fg = tk.Destructive
		if p.Href != "" && hovered {
			ha := float32(0.2)
			if tk.Dark {
				ha = 0.4
			}
			e.Background(theme.Over(tk.Background, tk.Destructive.Alpha(ha)))
		}
	case Outline:
		e.Border(1, tk.Border)
		if p.Href != "" && hovered {
			e.Background(tk.Muted)
			fg = tk.MutedForeground
		}
	case Ghost:
		if hovered {
			bg := tk.Muted
			if tk.Dark {
				bg = tk.Muted.Alpha(0.5)
			}
			e.Background(bg)
			fg = tk.MutedForeground
		}
	case Link:
		fg = tk.Primary
	default:
		e.Background(tk.Primary)
		fg = tk.PrimaryForeground
		if p.Href != "" && hovered {
			e.Background(tk.Primary.Alpha(0.8))
		}
	}
	if p.Color != (ui.Color{}) {
		e.Background(p.Color)
	}
	if p.TextColor != (ui.Color{}) {
		fg = p.TextColor
	}
	e.TextColor(fg)
	if p.Href != "" {
		e.Cursor(ui.CursorPointer)
		if e.Clicked() {
			c.OpenURL(p.Href)
		}
	}

	slot := func(atEnd bool) {
		if p.Spinner && p.SpinnerEnd == atEnd {
			sp := spinner.Spinner(c)
			sp.FontSize(12).TextColor(fg)
		} else if p.Icon != nil && p.IconEnd == atEnd {
			ui.Icon(c, p.Icon).FontSize(12).TextColor(fg)
		}
	}
	e.Children(func() {
		slot(false)
		if label != "" {
			t := ui.Text(c, label).SingleLine()
			if p.Variant == Link {
				t.UnderlineOffset(4)
				if hovered {
					t.Underline()
				}
			}
		}
		slot(true)
	})
	return e
}