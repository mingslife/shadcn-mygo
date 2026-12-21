// Package toggle is the shadcn/ui Toggle for MyGo: a pressable button that
// stays pressed, bound to the caller's bool signal.
package toggle

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Variant int

const (
	Default Variant = iota
	Outline
)

type Size int

const (
	SizeDefault Size = iota
	SizeSM
	SizeLG
)

type Props struct {
	// Variant picks the surface: Outline adds a border.
	Variant Variant
	// Size sets the height (36 default, 32 SM, 40 LG).
	Size Size
	// Icon draws a leading 16px SVG.
	Icon *ui.SVG
	// Disabled fades the toggle and stops it responding.
	Disabled bool
	// Title names the toggle for assistive technology.
	Title string
}

var transition = &ui.Transition{
	Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)},
	Colors:    true,
}

// Toggle draws the button toggling on.
func Toggle(on *ui.Signal[bool], label string, p Props) ui.Element {
	tk := theme.TokensOf()
	h, px := float32(36), float32(8)
	switch p.Size {
	case SizeSM:
		h, px = 32, 6
	case SizeLG:
		h, px = 40, 10
	}
	attrs := []s.Attr{
		s.Height(h),
		s.MinWidth(h),
		s.Padding(0, px, 0, px),
		s.Gap(4),
		s.Radius(tk.Radius - 2),
		s.Cursor(s.CursorPointer),
		s.Background(func() s.Color {
			if on.Get() {
				return theme.TokensOf().Accent
			}
			return s.Transparent
		}),
		s.TextColor(func() s.Color {
			t := theme.TokensOf()
			if on.Get() {
				return t.AccentForeground
			}
			return t.MutedForeground
		}),
		ui.Animate(transition),
	}
	if p.Variant == Outline {
		attrs = append(attrs, s.BorderWidth(1), s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })))
	}
	if p.Disabled {
		attrs = append(attrs, s.Opacity(0.5))
	} else {
		attrs = append(attrs,
			s.Hover(
				s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Accent })),
				s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.AccentForeground })),
			),
			s.FocusVisible(
				s.BorderWidth(1),
				s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring })),
				s.Shadow(s.BoxShadow{Spread: 3, Color: theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring.Alpha(0.5) })}),
			),
		)
	}

	e := ui.ToggleBase(on).Style(attrs...).FocusRing(false)
	if p.Title != "" {
		e.Label(p.Title)
	}
	if p.Disabled {
		e.Disabled(true)
	}
	e.Children(func() {
		if p.Icon != nil {
			ui.Icon(p.Icon).Style(s.FontSize(16))
		}
		if label != "" {
			ui.Text(label).Style(s.SingleLine(true), s.FontSize(14), s.FontWeight(500))
		}
	})
	return e
}
