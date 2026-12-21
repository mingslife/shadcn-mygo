// Package badge is the shadcn/ui Badge for MyGo: a small pill labeling
// status or counts, with icons or a spinner at either end.
package badge

import (
	"time"

	s "github.com/egoist/mygo/style"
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
	Color     s.Color
	TextColor s.Color
	// Href opens the url when the badge is clicked, as render={<a>}.
	Href string
}

var transition = &ui.Transition{
	Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)},
	Colors:    true,
}

// Badge draws a pill with label.
func Badge(label string, p Props) ui.Element {
	c := ui.Current()
	tk := theme.TokensOf()
	start := (p.Icon != nil && !p.IconEnd) || (p.Spinner && !p.SpinnerEnd)
	end := (p.Icon != nil && p.IconEnd) || (p.Spinner && p.SpinnerEnd)
	pl, pr := float32(8), float32(8)
	if start {
		pl = 4
	}
	if end {
		pr = 4
	}
	attrs := []s.Attr{
		s.Height(20),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(4),
		s.Padding(2, pr, 2, pl),
		s.Radius(999),
		s.FontSize(12),
		s.FontWeight(500),
		s.NoShrink(true),
		s.BorderWidth(1),
		s.BorderColor(s.Transparent),
		ui.Animate(transition),
	}

	fg := tk.Foreground
	var hoverAttrs []s.Attr
	switch p.Variant {
	case Secondary:
		attrs = append(attrs, s.Background(tk.Secondary))
		fg = tk.SecondaryForeground
		if p.Href != "" {
			hoverAttrs = append(hoverAttrs, s.Background(tk.Secondary.Alpha(0.8)))
		}
	case Destructive:
		a := float32(0.1)
		if tk.Dark {
			a = 0.2
		}
		attrs = append(attrs, s.Background(theme.Over(tk.Background, tk.Destructive.Alpha(a))))
		fg = tk.Destructive
		if p.Href != "" {
			ha := float32(0.2)
			if tk.Dark {
				ha = 0.4
			}
			hoverAttrs = append(hoverAttrs, s.Background(theme.Over(tk.Background, tk.Destructive.Alpha(ha))))
		}
	case Outline:
		attrs = append(attrs, s.BorderWidth(1), s.BorderColor(tk.Border))
		if p.Href != "" {
			hoverAttrs = append(hoverAttrs, s.Background(tk.Muted), s.TextColor(tk.MutedForeground))
		}
	case Ghost:
		bg := tk.Muted
		if tk.Dark {
			bg = tk.Muted.Alpha(0.5)
		}
		hoverAttrs = append(hoverAttrs, s.Background(bg), s.TextColor(tk.MutedForeground))
	case Link:
		fg = tk.Primary
	default:
		attrs = append(attrs, s.Background(tk.Primary))
		fg = tk.PrimaryForeground
		if p.Href != "" {
			hoverAttrs = append(hoverAttrs, s.Background(tk.Primary.Alpha(0.8)))
		}
	}
	if p.Color != (s.Color{}) {
		attrs = append(attrs, s.Background(p.Color))
		hoverAttrs = nil
	}
	if p.TextColor != (s.Color{}) {
		fg = p.TextColor
	}
	attrs = append(attrs, s.TextColor(fg))
	if len(hoverAttrs) > 0 {
		attrs = append(attrs, s.Hover(hoverAttrs...))
	}
	if p.Href != "" {
		attrs = append(attrs, s.Cursor(s.CursorPointer))
	}

	e := ui.Row().Style(attrs...)
	if p.Href != "" {
		e.OnClick(func() {
			c.OpenURL(p.Href)
		})
	}
	var hovered *ui.Signal[bool]
	if p.Variant == Link {
		hovered = ui.NewSignal(false)
		e.OnHover(hovered.Set)
	}

	slot := func(atEnd bool) {
		if p.Spinner && p.SpinnerEnd == atEnd {
			spinner.Spinner().Style(s.FontSize(12), s.TextColor(fg))
		} else if p.Icon != nil && p.IconEnd == atEnd {
			ui.Icon(p.Icon).Style(s.FontSize(12), s.TextColor(fg))
		}
	}
	e.Children(func() {
		slot(false)
		if label != "" {
			t := ui.Text(label).Style(s.SingleLine(true))
			if p.Variant == Link {
				t.Style(s.UnderlineOffset(4), s.Underline(hovered))
			}
		}
		slot(true)
	})
	return e
}
