// Package inputgroup is the shadcn/ui InputGroup for MyGo: a bordered
// rounded row holding a borderless input with optional inline addons; the
// focus ring wraps the whole group.
package inputgroup

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/internal/addonmark"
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
	// BlockStart and BlockEnd add a header above or a footer below the
	// field, as align="block-start" / "block-end"; nil skips them.
	BlockStart, BlockEnd func()
	// BlockStartBorder and BlockEndBorder add optional separators between
	// block addons and the field.
	BlockStartBorder, BlockEndBorder bool
	// Textarea swaps the single-line field for a growing multi-line one,
	// as InputGroupTextarea.
	Textarea bool
	// MinHeight sets the textarea's smallest height; 0 uses 64. Ignored by
	// the single-line field.
	MinHeight float32
	// Mono draws the field in the monospace font, for code.
	Mono bool
	// Password hides what the field holds, as type="password".
	Password bool
	// Radius overrides the shell's corner radius; 0 takes the theme's.
	Radius float32
	// Disabled fades the group and disables the field and its addons.
	Disabled bool
	// Invalid rings the group with the destructive color.
	Invalid bool
	// Control receives the built field for the current frame. Use it to bind
	// a Field label or description; do not retain the element across frames.
	Control *ui.Element
}

// InputGroup draws the row around *value.
func InputGroup(c *ui.Context, value *string, p Props) ui.Element {
	return group(c, p, func() ui.Element {
		tk := theme.TokensOf(c)
		var field ui.Element
		if p.Textarea {
			min := p.MinHeight
			if min <= 0 {
				min = 64
			}
			field = ui.TextAreaBase(c, value).Lines(3, 1<<20).MinHeight(min).
				Padding(8, 10).FillWidth().
				FontSize(14).TextColor(tk.Foreground).FocusRing(false).
				Border(0, ui.Transparent).Background(ui.Transparent)
		} else {
			field = ui.TextInputBase(c, value).Height(30).
				PaddingStart(fieldPad(p, true)).PaddingEnd(fieldPad(p, false)).Grow(1).
				FontSize(14).TextColor(tk.Foreground).FocusRing(false).
				Border(0, ui.Transparent).Background(ui.Transparent)
		}
		if p.Mono {
			field.Font("monospace")
		}
		if p.Password {
			field.Password()
		}
		if p.Placeholder != "" {
			field.Placeholder(p.Placeholder)
		}
		return field
	})
}

// Custom draws the group around a caller-supplied control. The callback must
// create and return the focusable control; style it for the group (transparent
// background, no border or own focus ring). Set Textarea for a vertical field.
func Custom(c *ui.Context, p Props, control func() ui.Element) ui.Element {
	return group(c, p, control)
}

// TimeInput draws the row around ui.TimeInput's segmented time-of-day
// field: hours and minutes take the focus and step on their own, so editing
// never touches the separator. MyGo's field has no seconds segment; the
// seconds of *tm are kept untouched.
func TimeInput(c *ui.Context, tm *time.Time, p Props) ui.Element {
	return group(c, p, func() ui.Element {
		tk := theme.TokensOf(c)
		field := ui.TimeInput(c, tm).Height(30).
			PaddingStart(fieldPad(p, true)).PaddingEnd(fieldPad(p, false)).Grow(1).
			FontSize(14).TextColor(tk.Foreground).FocusRing(false).
			Border(0, ui.Transparent).Background(ui.Transparent)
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
	radius := p.Radius
	if radius <= 0 {
		radius = tk.Radius
	}
	shell := ui.Column(c).Role(ui.RoleGroup).Radius(radius).
		Border(1, tk.Input).Background(bg).Shrink(0)
	if p.Width > 0 {
		shell.Width(p.Width)
	} else {
		shell.FillWidth()
	}
	if p.Disabled {
		shell.Disabled(true)
		// The disabled group fills with input/50 (dark /80), as
		// has-disabled:bg-input/50; Disabled halves the whole group once.
		a := float32(0.5)
		if tk.Dark {
			a = 0.8
		}
		bg = theme.Over(tk.Background, tk.Input.Alpha(a))
		shell.Background(bg)
	}

	focused := false
	buildField := func() {
		control := field().Invalid(p.Invalid)
		if p.Control != nil {
			*p.Control = control
		}
		focused = control.FocusWithin()
	}
	shell.Children(func() {
		if p.BlockStart != nil {
			blockAddon(c, p.BlockStart, true, p.BlockStartBorder)
		}
		if p.Textarea && p.Start == nil && p.End == nil {
			buildField()
		} else {
			row := ui.Row(c).AlignItems(ui.Center).FillWidth()
			if !p.Textarea {
				row.Height(32)
			}
			row.Children(func() {
				if p.Start != nil {
					addon(c, p.Start, true)
				}
				buildField()
				if p.End != nil {
					addon(c, p.End, false)
				}
			})
		}
		if p.BlockEnd != nil {
			blockAddon(c, p.BlockEnd, false, p.BlockEndBorder)
		}
	})

	if !p.Disabled && (focused || p.Invalid) {
		border, ring := tk.Ring, tk.Ring.Alpha(0.5)
		if p.Invalid {
			border, ring = tk.Destructive, tk.Destructive.Alpha(0.2)
			if tk.Dark {
				ring = tk.Destructive.Alpha(0.4)
			}
		}
		shell.Border(1, border).Shadow(0, 0, 0, 3, ring)
	}
	return shell
}

// blockAddon draws a header or footer with an optional separator.
func blockAddon(c *ui.Context, content func(), start, separator bool) {
	tk := theme.TokensOf(c)
	e := ui.Row(c).AlignItems(ui.Center).Gap(8).Padding(8, 10).FillWidth()
	if separator && start {
		e.BorderWidth(0, 0, 1, 0).BorderColor(tk.Input)
	} else if separator {
		e.BorderWidth(1, 0, 0, 0).BorderColor(tk.Input)
	}
	e.Children(content)
}

// addon pads only its outer edge: pl-2 at the start, pr-2 at the end, as
// cn-input-group-addon-align-inline-*. An addon holding a button or kbd
// pulls 4.8 / 2.4px toward the border (has-[>button]:-mr-[0.3rem],
// has-[>kbd]:-mr-[0.15rem]), so the button sits ~4px from the border.
func addon(c *ui.Context, content func(), start bool) {
	e := ui.Row(c).Center().Gap(8).Shrink(0)
	pull := ui.Local(e, "pull", func() float32 { return 0 })
	prev := addonmark.Push(pull)
	e.Children(func() {
		inner := ui.Row(c).Center().Gap(8)
		inner.Children(content)
	})
	addonmark.Pop(prev)
	if start {
		e.PaddingStart(8)
		e.MarginStart(-*pull)
	} else {
		e.PaddingEnd(8)
		e.MarginEnd(-*pull)
	}
}

// Text draws a muted addon label.
func Text(c *ui.Context, text string) ui.Element {
	return ui.Text(c, text).FontSize(14).TextColor(theme.TokensOf(c).MutedForeground)
}

// Icon draws a muted addon glyph.
func Icon(c *ui.Context, svg *ui.SVG) ui.Element {
	return ui.Icon(c, svg).FontSize(16).TextColor(theme.TokensOf(c).MutedForeground)
}
