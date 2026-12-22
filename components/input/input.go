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
	// Password hides what the field holds, as type="password".
	Password bool
	// File draws a file chooser button and the name in *value. Handle Clicked
	// on the returned element and update *value after choosing a file, e.g.
	// with mygo.Dialog.Open on platforms that support it.
	File bool
}

var transition = ui.ElementTransition{
	Duration: 150 * time.Millisecond,
	Ease:     ui.CubicBezier(0.4, 0, 0.2, 1),
	Colors:   true,
}

// Input draws a text field editing *value.
func Input(c *ui.Context, value *string, p Props) ui.Element {
	tk := theme.TokensOf(c)
	if p.File {
		return fileInput(c, value, p)
	}
	e := ui.TextInputBase(c, value).
		Height(32).PaddingX(10).Radius(tk.Radius).
		FontSize(14).TextColor(tk.Foreground).
		FocusRing(false).Transition(transition).Invalid(p.Invalid)
	if p.Placeholder != "" {
		e.Placeholder(p.Placeholder)
	}
	if p.Password {
		e.Password()
	}

	border, bg := tk.Input, ui.Transparent
	if tk.Dark {
		bg = theme.Over(tk.Background, tk.Input.Alpha(0.3))
	}
	if p.Disabled {
		e.Disabled(true).DimDisabled(false).Opacity(0.5)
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

// fileInput draws the native file input's look: a bordered field holding a
// "Choose File" segment and the chosen file's name, "No file chosen" while
// *value is empty. The returned button reports clicks to the caller.
func fileInput(c *ui.Context, value *string, p Props) ui.Element {
	tk := theme.TokensOf(c)
	bg := ui.Transparent
	if tk.Dark {
		bg = theme.Over(tk.Background, tk.Input.Alpha(0.3))
	}
	e := ui.ButtonBase(c).Height(32).Justify(ui.Start).AlignItems(ui.Center).Gap(8).
		PaddingStart(3).PaddingEnd(10).
		Radius(tk.Radius).Border(1, tk.Input).Background(bg).
		FontSize(14).TextColor(tk.Foreground).Shrink(0).
		FocusRing(false).Invalid(p.Invalid)
	if p.Disabled {
		e.Disabled(true).DimDisabled(false).Opacity(0.5)
	}
	e.Children(func() {
		btn := ui.Row(c).Height(24).Center().PaddingX(8).Radius(tk.Radius-2).
			Background(theme.Over(tk.Background, tk.Muted.Alpha(0.5))).
			Border(1, tk.Input).Shrink(0)
		btn.Children(func() {
			ui.Text(c, "Choose File").FontSize(13).SingleLine()
		})
		name := *value
		color := tk.Foreground
		if name == "" {
			name, color = "No file chosen", tk.MutedForeground
		}
		ui.Text(c, name).FontSize(13).SingleLine().TextColor(color)
	})
	if p.Invalid {
		border := tk.Destructive
		if tk.Dark {
			border = theme.Over(tk.Background, tk.Destructive.Alpha(0.5))
		}
		e.Border(1, border)
	}
	if !p.Disabled && e.Focused() {
		ring := tk.Ring.Alpha(0.5)
		if p.Invalid {
			ring = tk.Destructive.Alpha(0.2)
			if tk.Dark {
				ring = tk.Destructive.Alpha(0.4)
			}
		} else {
			e.Border(1, tk.Ring)
		}
		e.Shadow(0, 0, 0, 3, ring)
	}
	return e
}
