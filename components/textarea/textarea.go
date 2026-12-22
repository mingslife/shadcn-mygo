// Package textarea is the shadcn/ui Textarea for MyGo: a multi-line text
// field bound to the caller's string, at least 64 DIPs tall.
package textarea

import (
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
	// MinRows is the smallest line count the field shrinks to (default 3,
	// never below 64 DIPs). The field grows with its content up to MaxRows.
	MinRows int
	// MaxRows caps the growth; past it the field scrolls. 0 means no cap:
	// the field keeps growing with its content, as CSS field-sizing-content.
	MaxRows int
	// Height fixes the field's height in DIPs, disabling auto-grow.
	Height float32
}

// Textarea draws a multi-line field editing *value. By default it grows
// with its content (field-sizing-content); set Height to fix it.
func Textarea(c *ui.Context, value *string, p Props) ui.Element {
	tk := theme.TokensOf(c)
	minRows := p.MinRows
	if minRows < 1 {
		minRows = 3
	}
	maxRows := p.MaxRows
	if maxRows < minRows {
		maxRows = minRows
	}
	if p.MaxRows == 0 {
		maxRows = 1 << 20 // no cap: grow with the content
	}
	e := ui.TextAreaBase(c, value).
		Lines(minRows, maxRows).MinHeight(64).
		Padding(8, 10).Radius(tk.Radius).
		FontSize(14).TextColor(tk.Foreground).
		FocusRing(false)
	if p.Height > 0 {
		e.Height(p.Height)
	}
	if p.Placeholder != "" {
		e.Placeholder(p.Placeholder)
	}

	border, bg := tk.Input, ui.Transparent
	if tk.Dark {
		bg = theme.Over(tk.Background, tk.Input.Alpha(0.3))
	}
	if p.Disabled {
		// Disabled halves the opacity itself.
		e.Disabled(true)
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
			}
		}
		e.Border(1, border).Shadow(0, 0, 0, 3, ring)
	} else if p.Invalid {
		border = tk.Destructive
		e.Border(1, border)
	}
	return e
}
