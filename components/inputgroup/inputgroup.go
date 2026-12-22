// Package inputgroup is the shadcn/ui InputGroup for MyGo: a bordered
// rounded row holding a borderless input with optional inline addons; the
// focus ring wraps the whole group.
package inputgroup

import (
	"time"

	s "github.com/egoist/mygo/style"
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
	// Control receives the built field element.
	Control *ui.Element
}

// InputGroup draws the row around value.
func InputGroup(value *ui.Signal[string], p Props) ui.Element {
	return group(p, func() ui.Element {
		fg := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })
		if p.Textarea {
			minH := p.MinHeight
			if minH <= 0 {
				minH = 64
			}
			attrs := []s.Attr{
				s.MinHeight(minH),
				s.Padding(8, 10),
				s.Width(s.Fill),
				s.FontSize(14),
				s.TextColor(fg),
				s.BorderWidth(0),
				s.BorderColor(s.Transparent),
				s.Background(s.Transparent),
			}
			if p.Mono {
				attrs = append(attrs, s.Font("monospace"))
			}
			field := ui.TextAreaBase(value).Lines(3, 1<<20)
			field.Style(attrs...).FocusRing(false)
			if p.Placeholder != "" {
				field.Placeholder(p.Placeholder)
			}
			return field.Element
		}

		attrs := []s.Attr{
			s.Height(30),
			s.PaddingStart(fieldPad(p, true)),
			s.PaddingEnd(fieldPad(p, false)),
			s.Grow(1),
			s.FontSize(14),
			s.TextColor(fg),
			s.BorderWidth(0),
			s.BorderColor(s.Transparent),
			s.Background(s.Transparent),
		}
		if p.Mono {
			attrs = append(attrs, s.Font("monospace"))
		}
		field := ui.TextInputBase(value)
		field.Style(attrs...).FocusRing(false)
		if p.Password {
			field.Password(true)
		}
		if p.Placeholder != "" {
			field.Placeholder(p.Placeholder)
		}
		return field.Element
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
		return ui.TimeInput(tm).Style(
			s.Height(30),
			s.PaddingStart(fieldPad(p, true)),
			s.PaddingEnd(fieldPad(p, false)),
			s.Grow(1),
			s.FontSize(14),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
			s.BorderWidth(0),
			s.BorderColor(s.Transparent),
			s.Background(s.Transparent),
		).FocusRing(false)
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
		if t.Dark {
			return theme.Over(t.Background, t.Input.Alpha(0.3))
		}
		return s.Transparent
	})
	radius := p.Radius
	if radius <= 0 {
		radius = tk.Radius
	}
	border := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if p.Invalid {
			return t.Destructive
		}
		return t.Input
	})
	attrs := []s.Attr{
		s.Radius(radius),
		s.BorderWidth(1),
		s.BorderColor(border),
		s.Background(bg),
		s.NoShrink(true),
	}
	if p.Width > 0 {
		attrs = append(attrs, s.Width(p.Width))
	} else {
		attrs = append(attrs, s.Width(s.Fill))
	}
	if !p.Disabled {
		if p.Invalid {
			ring := theme.Adaptive(func(t *theme.Tokens) s.Color {
				if t.Dark {
					return t.Destructive.Alpha(0.4)
				}
				return t.Destructive.Alpha(0.2)
			})
			attrs = append(attrs, s.Shadow(s.BoxShadow{Spread: 3, Color: ring}))
		} else {
			attrs = append(attrs, s.FocusWithin(
				s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring })),
				s.Shadow(s.BoxShadow{Spread: 3, Color: theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring.Alpha(0.5) })}),
			))
		}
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
			ui.Row().Style(rowAttrs...).Children(func() {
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
	attrs := []s.Attr{s.Align(s.Center), s.Gap(8), s.Padding(8, 10), s.Width(s.Fill)}
	if separator && start {
		attrs = append(attrs,
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Input })),
		)
	} else if separator {
		attrs = append(attrs,
			s.BorderWidth(1, 0, 0, 0),
			s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Input })),
		)
	}
	ui.Row().Style(attrs...).Children(content)
}

// addon pads only its outer edge: pl-2 at the start, pr-2 at the end, as
// cn-input-group-addon-align-inline-*.
func addon(content func(), start bool) {
	attrs := []s.Attr{s.Align(s.Center), s.Justify(s.Center), s.Gap(8), s.NoShrink(true)}
	if start {
		attrs = append(attrs, s.PaddingStart(8))
	} else {
		attrs = append(attrs, s.PaddingEnd(8))
	}
	ui.Row().Style(attrs...).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(content)
	})
}

// Text draws a muted addon label.
func Text(text string) ui.Element {
	return ui.Text(text).Style(
		s.FontSize(14),
		s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
	)
}

// Icon draws a muted addon glyph.
func Icon(svg *ui.SVG) ui.Element {
	return ui.Icon(svg).Style(
		s.FontSize(16),
		s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
	)
}
