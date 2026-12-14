// Package inputgroup is the shadcn/ui InputGroup for MyGo: a bordered
// rounded row holding a borderless input with optional inline addons; the
// focus ring wraps the whole group.
package inputgroup

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Props struct {
	// Width sets the group width; 0 fills the parent.
	Width float32
	// Placeholder shows in the input while it is empty.
	Placeholder string
	// Start and End add inline content (an icon, text or a button) at the
	// group's edges; nil skips them.
	Start, End func()
	// Disabled fades the group and stops the input responding.
	Disabled bool
	// Invalid rings the group with the destructive color.
	Invalid bool
}

// InputGroup draws the row around *value.
func InputGroup(c *ui.Context, value *string, p Props) ui.Element {
	tk := theme.TokensOf(c)
	bg := ui.Transparent
	if tk.Dark {
		bg = theme.Over(tk.Background, tk.Input.Alpha(0.3))
	}
	row := ui.Row(c).Height(32).Center().Radius(tk.Radius).
		Border(1, tk.Input).Background(bg).Shrink(0)
	if p.Width > 0 {
		row.Width(p.Width)
	} else {
		row.FillWidth()
	}
	if p.Disabled {
		row.Opacity(0.5)
	}

	focused := false
	row.Children(func() {
		if p.Start != nil {
			addon(c, p.Start)
		}
		field := ui.TextInputBase(c, value).Height(30).PaddingX(10).Grow(1).
			FontSize(14).TextColor(tk.Foreground).FocusRing(false).
			Border(0, ui.Transparent).Background(ui.Transparent)
		if p.Placeholder != "" {
			field.Placeholder(p.Placeholder)
		}
		if p.Disabled {
			field.Disabled(true)
		}
		focused = field.Focused()
		if p.End != nil {
			addon(c, p.End)
		}
	})

	if !p.Disabled && focused {
		border, ring := tk.Ring, tk.Ring.Alpha(0.5)
		if p.Invalid {
			border, ring = tk.Destructive, tk.Destructive.Alpha(0.2)
			if tk.Dark {
				ring = tk.Destructive.Alpha(0.4)
			}
		}
		row.Border(1, border).Shadow(0, 0, 0, 3, ring)
	}
	return row
}

func addon(c *ui.Context, content func()) {
	e := ui.Row(c).Center().Gap(8).PaddingX(8).Shrink(0)
	e.Children(func() {
		inner := ui.Row(c).Center().Gap(8)
		inner.Children(content)
	})
}

// Text draws a muted addon label.
func Text(c *ui.Context, text string) ui.Element {
	return ui.Text(c, text).FontSize(14).TextColor(theme.TokensOf(c).MutedForeground)
}

// Icon draws a muted addon glyph.
func Icon(c *ui.Context, svg *ui.SVG) ui.Element {
	return ui.Icon(c, svg).FontSize(16).TextColor(theme.TokensOf(c).MutedForeground)
}
