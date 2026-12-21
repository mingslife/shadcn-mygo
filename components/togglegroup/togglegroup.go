// Package togglegroup is the shadcn/ui Toggle Group for MyGo: a row (or
// column) of toggles sharing one pressed set, bound to the caller's bool signals.
package togglegroup

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Orientation lays the toggles out.
type Orientation int

const (
	Horizontal Orientation = iota
	Vertical
)

type Props struct {
	// Orientation lays the items in a row (default) or a column.
	Orientation Orientation
}

var transition = &ui.Transition{
	Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)},
	Colors:    true,
}

// Group opens the shared track; build Items inside content.
func Group(p Props, content func()) ui.Element {
	tk := theme.TokensOf()
	var g ui.Element
	if p.Orientation == Vertical {
		g = ui.Column()
	} else {
		g = ui.Row()
	}
	g.Style(
		s.Gap(1),
		s.Padding(3),
		s.Radius(tk.Radius),
		s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted })),
		s.NoShrink(true),
	)
	g.Children(content)
	return g
}

// Item draws one toggle of the group, pressing with on.
func Item(on *ui.Signal[bool], label string, icon *ui.SVG) ui.Element {
	tk := theme.TokensOf()
	e := ui.ToggleBase(on).Style(
		s.Height(28),
		s.MinWidth(28),
		s.Padding(0, 8, 0, 8),
		s.Gap(4),
		s.Radius(tk.Radius-3),
		s.Cursor(s.CursorPointer),
		s.Background(func() s.Color {
			if on.Get() {
				return theme.TokensOf().Background
			}
			return s.Transparent
		}),
		s.TextColor(func() s.Color {
			t := theme.TokensOf()
			if on.Get() {
				return t.Foreground
			}
			return t.MutedForeground
		}),
		s.Shadow(func() s.BoxShadow {
			if on.Get() {
				return s.BoxShadow{Y: 1, Blur: 3, Color: s.RGBA(0, 0, 0, 0.1)}
			}
			return s.BoxShadow{}
		}),
		s.FocusVisible(
			s.BorderWidth(1),
			s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring })),
			s.Shadow(s.BoxShadow{Spread: 3, Color: theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring.Alpha(0.5) })}),
		),
		ui.Animate(transition),
	).FocusRing(false)
	e.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.FontSize(16))
		}
		if label != "" {
			ui.Text(label).Style(s.SingleLine(true), s.FontSize(14), s.FontWeight(500))
		}
	})
	return e
}
