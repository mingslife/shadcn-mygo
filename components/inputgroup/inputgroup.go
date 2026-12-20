// Package inputgroup is the shadcn/ui InputGroup for MyGo: a bordered
// rounded row holding a borderless input with optional inline addons; the
// focus ring wraps the whole group.
package inputgroup

import (
	"time"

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
	return group(c, p, func() ui.Element {
		tk := theme.TokensOf(c)
		field := ui.TextInputBase(c, value).Height(30).
			Padding(0, fieldPad(p, false), 0, fieldPad(p, true)).Grow(1).
			FontSize(14).TextColor(tk.Foreground).FocusRing(false).
			Border(0, ui.Transparent).Background(ui.Transparent)
		if p.Placeholder != "" {
			field.Placeholder(p.Placeholder)
		}
		if p.Disabled {
			field.Disabled(true)
		}
		return field
	})
}

// TimeInput draws the row around ui.TimeInput's segmented time-of-day
// field: hours and minutes take the focus and step on their own, so editing
// never touches the separator. MyGo's field has no seconds segment; the
// seconds of *tm are kept untouched.
func TimeInput(c *ui.Context, tm *time.Time, p Props) ui.Element {
	return group(c, p, func() ui.Element {
		tk := theme.TokensOf(c)
		field := ui.TimeInput(c, tm).Height(30).
			Padding(0, fieldPad(p, false), 0, fieldPad(p, true)).Grow(1).
			FontSize(14).TextColor(tk.Foreground).FocusRing(false).
			Border(0, ui.Transparent).Background(ui.Transparent)
		if p.Disabled {
			field.Disabled(true)
		}
		return field
	})
}

// fieldPad mirrors cn-input-group: the input's padding on an addon's side
// shrinks to 6 (pl-1.5 / pr-1.5), the free side keeps 10.
func fieldPad(p Props, start bool) float32 {
	if start && p.Start != nil {
		return 6
	}
	if !start && p.End != nil {
		return 6
	}
	return 10
}

func group(c *ui.Context, p Props, field func() ui.Element) ui.Element {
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
			addon(c, p.Start, true)
		}
		focused = field().FocusWithin()
		if p.End != nil {
			addon(c, p.End, false)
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

// addon pads only its outer edge: pl-2 at the start, pr-2 at the end, as
// cn-input-group-addon-align-inline-*.
func addon(c *ui.Context, content func(), start bool) {
	pad := []float32{0, 8, 0, 0}
	if start {
		pad = []float32{0, 0, 0, 8}
	}
	e := ui.Row(c).Center().Gap(8).Padding(pad...).Shrink(0)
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
