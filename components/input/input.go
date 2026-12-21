// Package input is the shadcn/ui Input for MyGo: a single-line text field
// bound to the caller's signal.
package input

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Props struct {
	// Placeholder shows in muted text while the value is empty.
	Placeholder string
	// Disabled fades the field to 50% and stops it responding.
	Disabled bool
	// Invalid rings the field with the destructive color, as aria-invalid.
	Invalid bool
}

var transition = &ui.Transition{
	Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)},
	Colors:    true,
}

// Input draws a text field editing value.
func Input(value *ui.Signal[string], p Props) ui.Element {
	tk := theme.TokensOf()
	base := ui.TextInputBase(value)
	if p.Placeholder != "" {
		base.Placeholder(p.Placeholder)
	}

	border := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if p.Invalid {
			if t.Dark {
				return theme.Over(t.Background, t.Destructive.Alpha(0.5))
			}
			return t.Destructive
		}
		return t.Input
	})
	bg := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if p.Disabled {
			if t.Dark {
				return theme.Over(t.Background, t.Input.Alpha(0.8))
			}
			return theme.Over(t.Background, t.Input.Alpha(0.5))
		}
		if t.Dark {
			return theme.Over(t.Background, t.Input.Alpha(0.3))
		}
		return s.Transparent
	})
	fg := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })

	attrs := []s.Attr{
		s.Height(32),
		s.Padding(0, 10, 0, 10),
		s.Radius(tk.Radius),
		s.FontSize(14),
		s.TextColor(fg),
		s.Background(bg),
		s.BorderWidth(1),
		s.BorderColor(border),
		ui.Animate(transition),
	}
	if p.Disabled {
		attrs = append(attrs, s.Opacity(0.5))
	} else {
		focusBorder := theme.Adaptive(func(t *theme.Tokens) s.Color {
			if p.Invalid {
				if t.Dark {
					return theme.Over(t.Background, t.Destructive.Alpha(0.5))
				}
				return t.Destructive
			}
			return t.Ring
		})
		focusRing := theme.Adaptive(func(t *theme.Tokens) s.Color {
			if p.Invalid {
				if t.Dark {
					return t.Destructive.Alpha(0.4)
				}
				return t.Destructive.Alpha(0.2)
			}
			return t.Ring.Alpha(0.5)
		})
		attrs = append(attrs, s.Focused(
			s.BorderWidth(1),
			s.BorderColor(focusBorder),
			s.Shadow(s.BoxShadow{Spread: 3, Color: focusRing}),
		))
	}

	e := base.Style(attrs...).FocusRing(false)
	if p.Disabled {
		e.Disabled(true)
	}
	return e
}
