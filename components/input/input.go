// Package input is the shadcn/ui Input for MyGo: a single-line text field
// bound to the caller's string. State lives behind the pointer; query the
// returned element for Focused and Changed.
package input

import (
	"time"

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

var transition = ui.ElementTransition{
	Duration: 150 * time.Millisecond,
	Ease:     ui.CubicBezier(0.4, 0, 0.2, 1),
	Colors:   true,
}

// Input draws a text field editing *value.
func Input(c *ui.Context, value *string, p Props) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.TextInputBase(c, value).
		Height(32).PaddingX(10).Radius(tk.Radius).
		FontSize(14).TextColor(tk.Foreground).
		FocusRing(false).Transition(transition)
	if p.Placeholder != "" {
		e.Placeholder(p.Placeholder)
	}

	border, bg := tk.Input, ui.Transparent
	if tk.Dark {
		bg = theme.Over(tk.Background, tk.Input.Alpha(0.3))
	}
	if p.Disabled {
		e.Disabled(true).Opacity(0.5)
		bg = theme.Over(tk.Background, tk.Input.Alpha(0.5))
		if tk.Dark {
			bg = theme.Over(tk.Background, tk.Input.Alpha(0.8))
		}
	}
	e.Background(bg).Border(1, border)

	if !p.Disabled && e.Focused() {
		ring := tk.Ring.Alpha(0.5)
		border = tk.Ring
		if p.Invalid {
			ring = tk.Destructive.Alpha(0.2)
			border = tk.Destructive
			if tk.Dark {
				ring = tk.Destructive.Alpha(0.4)
				border = theme.Over(tk.Background, tk.Destructive.Alpha(0.5))
			}
		}
		e.Border(1, border).Shadow(0, 0, 0, 3, ring)
	} else if p.Invalid {
		border = tk.Destructive
		if tk.Dark {
			border = theme.Over(tk.Background, tk.Destructive.Alpha(0.5))
		}
		e.Border(1, border)
	}
	return e
}
