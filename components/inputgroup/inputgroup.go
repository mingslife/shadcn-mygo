// Package inputgroup is the shadcn/ui InputGroup for MyGo: a bordered
// rounded row holding a borderless input with optional inline addons; the
// focus ring wraps the whole group.
package inputgroup

import (
	"time"

	s "github.com/egoist/mygo/style"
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
	// Control receives the built field. Use it to bind a Field label or
	// description.
	Control *ui.Element
}

// InputGroup draws the row around value.
func InputGroup(value *ui.Signal[string], p Props) ui.Element {
	return group(p, func() ui.Element {
		tk := theme.TokensOf()
		var field ui.Element
		if p.Textarea {
			min := p.MinHeight
			if min <= 0 {
				min = 64
			}
			field = ui.TextAreaBase(value).Lines(3, 1<<20).Style(
				s.MinHeight(min), s.Padding(8, 10), s.Width(s.Fill), s.FontSize(14),
				s.TextColor(tk.Foreground), s.BorderWidth(0), s.BorderColor(s.Transparent), s.Background(s.Transparent),
			).FocusRing(false)
		} else {
			ti := ui.TextInputBase(value)
			ti.Style(
				s.Height(30), s.PaddingStart(fieldPad(p, true)), s.PaddingEnd(fieldPad(p, false)),
				s.Grow(1), s.FontSize(14), s.TextColor(tk.Foreground),
				s.BorderWidth(0), s.BorderColor(s.Transparent), s.Background(s.Transparent),
			).FocusRing(false)
			if p.Mono {
				ti.Style(s.Font("monospace"))
			}
			if p.Password {
				ti.Password(true)
			}
			if p.Placeholder != "" {
				ti.Placeholder(p.Placeholder)
			}
			ti.Invalid(p.Invalid)
			field = ti.Element
		}
		if p.Textarea {
			if p.Mono {
				field.Style(s.Font("monospace"))
			}
			if p.Placeholder != "" {
				field.Placeholder(p.Placeholder)
			}
			field.Invalid(p.Invalid)
		}
		return field
	})
}

// Custom draws the group around a caller-supplied control. The callback must
// create and return the focusable control; style it for the group (transparent
// background, no border or own focus ring). Set Textarea for a vertical field.
func Custom(p Props, control func() ui.Element) ui.Element {
	return group(p, control)
}

// TimeInput draws the row around ui.TimeInput's segmented time-of-day
// field: hours and minutes take the focus and step on their own, so editing
// never touches the separator.
func TimeInput(tm *ui.Signal[time.Time], p Props) ui.Element {
	return group(p, func() ui.Element {
		tk := theme.TokensOf()
		field := ui.TimeInput(tm).Style(
			s.Height(30), s.PaddingStart(fieldPad(p, true)), s.PaddingEnd(fieldPad(p, false)),
			s.Grow(1), s.FontSize(14), s.TextColor(tk.Foreground),
			s.BorderWidth(0), s.BorderColor(s.Transparent), s.Background(s.Transparent),
		).FocusRing(false)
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

func group(p Props, field func() ui.Element) ui.Element {
	tk := theme.TokensOf()
	bg := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if p.Disabled {
			a := float32(0.5)
			if t.Dark {
				a = 0.8
			}
			return theme.Over(t.Background, t.Input.Alpha(a))
		}
		if t.Dark {
			return theme.Over(t.Background, t.Input.Alpha(0.3))
		}
		return s.Transparent
	})
	border := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if p.Invalid {
			if t.Dark {
				return t.Destructive.Alpha(0.5)
			}
			return t.Destructive
		}
		return t.Input
	})
	radius := p.Radius
	if radius <= 0 {
		radius = tk.Radius
	}
	attrs := []s.Attr{
		s.Radius(radius), s.BorderWidth(1), s.BorderColor(border), s.Background(bg), s.NoShrink(true),
	}
	if p.Width > 0 {
		attrs = append(attrs, s.Width(p.Width))
	} else {
		attrs = append(attrs, s.Width(s.Fill))
	}
	if p.Invalid {
		ring := theme.Adaptive(func(t *theme.Tokens) s.Color {
			if t.Dark {
				return t.Destructive.Alpha(0.4)
			}
			return t.Destructive.Alpha(0.2)
		})
		attrs = append(attrs, s.Shadow(s.BoxShadow{Spread: 3, Color: ring}))
	} else if !p.Disabled {
		attrs = append(attrs, s.FocusWithin(
			s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring })),
			s.Shadow(s.BoxShadow{Spread: 3, Color: theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring.Alpha(0.5) })}),
		))
	}
	shell := ui.Column().Role(ui.RoleGroup).Style(attrs...)
	if p.Disabled {
		shell.Disabled(true)
	}

	buildField := func() {
		control := field().Invalid(p.Invalid)
		if p.Control != nil {
			*p.Control = control
		}
	}
	shell.Children(func() {
		if p.BlockStart != nil {
			blockAddon(p.BlockStart, true, p.BlockStartBorder)
		}
		if p.Textarea && p.Start == nil && p.End == nil {
			buildField()
		} else {
			rowAttrs := []s.Attr{s.Align(s.Center), s.Width(s.Fill)}
			if !p.Textarea {
				rowAttrs = append(rowAttrs, s.Height(32))
			}
			row := ui.Row().Style(rowAttrs...)
			row.Children(func() {
				if p.Start != nil {
					addon(p.Start, true)
				}
				buildField()
				if p.End != nil {
					addon(p.End, false)
				}
			})
		}
		if p.BlockEnd != nil {
			blockAddon(p.BlockEnd, false, p.BlockEndBorder)
		}
	})
	return shell
}

// blockAddon draws a header or footer with an optional separator.
func blockAddon(content func(), start, separator bool) {
	e := ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Padding(8, 10), s.Width(s.Fill))
	if separator {
		if start {
			e.Style(s.BorderWidth(0, 0, 1, 0), s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Input })))
		} else {
			e.Style(s.BorderWidth(1, 0, 0, 0), s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Input })))
		}
	}
	e.Children(content)
}

// addon pads only its outer edge: pl-2 at the start, pr-2 at the end, as
// cn-input-group-addon-align-inline-*. An addon holding a button or kbd
// pulls 4.8 / 2.4px toward the border (has-[>button]:-mr-[0.3rem],
// has-[>kbd]:-mr-[0.15rem]), so the button sits ~4px from the border.
func addon(content func(), start bool) {
	e := ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(8), s.NoShrink(true))
	var pull float32
	prev := addonmark.Push(&pull)
	e.Children(func() {
		inner := ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(8))
		inner.Children(content)
	})
	addonmark.Pop(prev)
	if start {
		e.Style(s.PaddingStart(8), s.MarginStart(-pull))
	} else {
		e.Style(s.PaddingEnd(8), s.MarginEnd(-pull))
	}
}

// Text draws a muted addon label.
func Text(text string) ui.Element {
	return ui.Text(text).Style(s.FontSize(14), s.TextColor(theme.TokensOf().MutedForeground))
}

// Icon draws a muted addon glyph.
func Icon(svg *ui.SVG) ui.Element {
	return ui.Icon(svg).Style(s.FontSize(16), s.TextColor(theme.TokensOf().MutedForeground))
}
