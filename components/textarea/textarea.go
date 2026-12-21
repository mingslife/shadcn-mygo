// Package textarea is the shadcn/ui Textarea for MyGo: a multi-line text
// field bound to the caller's signal, at least 64 DIPs tall.
package textarea

import (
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
	// MinRows is the smallest line count the field shrinks to (default 3,
	// never below 64 DIPs). The field grows with its content up to MaxRows.
	MinRows int
	// MaxRows caps the growth; past it the field scrolls. 0 means no cap:
	// the field keeps growing with its content, as CSS field-sizing-content.
	MaxRows int
	// Height fixes the field's height in DIPs, disabling auto-grow.
	Height float32
}

// Textarea draws a multi-line field editing value. By default it grows
// with its content (field-sizing-content); set Height to fix it.
func Textarea(value *ui.Signal[string], p Props) ui.Element {
	tk := theme.TokensOf()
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
	base := ui.TextAreaBase(value).Lines(minRows, maxRows)
	if p.Placeholder != "" {
		base.Placeholder(p.Placeholder)
	}

	border := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if p.Invalid {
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
		s.MinHeight(64),
		s.Padding(8, 10),
		s.Radius(tk.Radius),
		s.FontSize(14),
		s.TextColor(fg),
		s.Background(bg),
		s.BorderWidth(1),
		s.BorderColor(border),
	}
	if p.Height > 0 {
		attrs = append(attrs, s.Height(p.Height))
	}
	if p.Disabled {
		attrs = append(attrs, s.Opacity(0.5))
	} else {
		focusBorder := theme.Adaptive(func(t *theme.Tokens) s.Color {
			if p.Invalid {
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
