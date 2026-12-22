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
	// Variant picks the surface: Outline adds an input-colored border.
	Variant Variant
	// Size sets the height (32 default, 28 SM, 36 LG).
	Size Size
	// Icon draws a leading SVG (16px, 14 at SM).
	Icon *ui.SVG
	// IconOn replaces Icon while pressed, as the bookmark filling in.
	IconOn *ui.SVG
	// Disabled fades the toggle and stops it responding.
	Disabled bool
	// Title names the toggle for assistive technology.
	Title string
}

var transition = &ui.Transition{
	Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)},
	Colors:    true,
}

// Base draws the styled toggle without children, for callers building
// their own content (a toggle group's custom item).
func Base(on *ui.Signal[bool], p Props) ui.Element {
	tk := theme.TokensOf()
	h, fs := float32(32), float32(14)
	radius := tk.Radius
	switch p.Size {
	case SizeSM:
		h, fs = 28, 12.8
		radius = min(tk.Radius-2, 12)
	case SizeLG:
		h = 36
	}
	// px-2.5; a leading icon tightens the start (pl-2, pl-1.5 at SM).
	pl := float32(10)
	if p.Icon != nil || p.IconOn != nil {
		pl = 8
		if p.Size == SizeSM {
			pl = 6
		}
	}
	muted := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted })
	attrs := []s.Attr{
		s.Height(h),
		s.MinWidth(h),
		s.PaddingStart(pl),
		s.PaddingEnd(10),
		s.Gap(4),
		s.Radius(radius),
		s.Cursor(s.CursorPointer),
		s.FontSize(fs),
		s.FontWeight(500),
		s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
		ui.Animate(transition),
	}
	if p.Variant == Outline {
		attrs = append(attrs, s.BorderWidth(1), s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Input })))
	}
	if p.Disabled {
		// Disabled already dims by half; another opacity would double it.
		attrs = append(attrs, s.Opacity(1))
	} else {
		// nova: the label stays foreground; hover and pressed wash muted.
		attrs = append(attrs,
			s.Hover(s.Background(muted)),
			s.Checked(s.Background(muted)),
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
	return e
}

// Toggle draws the button toggling on.
func Toggle(on *ui.Signal[bool], label string, p Props) ui.Element {
	e := Base(on, p)
	fs, iconSize := float32(14), float32(16)
	if p.Size == SizeSM {
		fs, iconSize = 12.8, 14
	}
	e.Children(func() {
		if p.Icon != nil || p.IconOn != nil {
			// The pressed icon swaps in while on, as the bookmark filling in.
			ui.Icon(func() *ui.SVG {
				if on.Get() && p.IconOn != nil {
					return p.IconOn
				}
				return p.Icon
			}).Style(s.FontSize(iconSize))
		}
		if label != "" {
			ui.Text(label).Style(s.SingleLine(true), s.FontSize(fs), s.FontWeight(500))
		}
	})
	return e
}
