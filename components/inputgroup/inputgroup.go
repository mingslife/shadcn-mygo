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
	// Disabled fades the group and stops the input responding.
	Disabled bool
	// Invalid rings the group with the destructive color.
	Invalid bool
}

// InputGroup draws the row around value.
func InputGroup(value *ui.Signal[string], p Props) ui.Element {
	return group(p, func() ui.Element {
		ti := ui.TextInputBase(value)
		if p.Placeholder != "" {
			ti.Placeholder(p.Placeholder)
		}
		field := ti.Style(
			s.Height(30), s.Padding(0, fieldPad(p, false), 0, fieldPad(p, true)),
			s.Grow(1), s.FontSize(14),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
			s.BorderWidth(0), s.BorderColor(s.Transparent), s.Background(s.Transparent),
		).FocusRing(false)
		if p.Disabled {
			field.Disabled(true)
		}
		return field
	})
}

// TimeInput draws the row around ui.TimeInput's segmented time-of-day
// field: hours and minutes take the focus and step on their own, so editing
// never touches the separator. MyGo's field has no seconds segment; the
// seconds of tm are kept untouched.
func TimeInput(tm *ui.Signal[time.Time], p Props) ui.Element {
	return group(p, func() ui.Element {
		field := ui.TimeInput(tm).Style(
			s.Height(30), s.Padding(0, fieldPad(p, false), 0, fieldPad(p, true)),
			s.Grow(1), s.FontSize(14),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
			s.BorderWidth(0), s.BorderColor(s.Transparent), s.Background(s.Transparent),
		).FocusRing(false)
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

func group(p Props, field func() ui.Element) ui.Element {
	tk := theme.TokensOf()
	attrs := []s.Attr{
		s.Height(32), s.Align(s.Center), s.Justify(s.Center),
		s.Radius(tk.Radius), s.BorderWidth(1),
		s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Input })),
		s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color {
			if t.Dark {
				return theme.Over(t.Background, t.Input.Alpha(0.3))
			}
			return s.Transparent
		})),
		s.NoShrink(true),
	}
	if p.Width > 0 {
		attrs = append(attrs, s.Width(p.Width))
	} else {
		attrs = append(attrs, s.Width(s.Fill))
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
		attrs = append(attrs, s.FocusWithin(
			s.BorderColor(focusBorder),
			s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 3, Color: focusRing}),
		))
	}

	row := ui.Row().Style(attrs...)
	row.Children(func() {
		if p.Start != nil {
			addon(p.Start, true)
		}
		field()
		if p.End != nil {
			addon(p.End, false)
		}
	})
	return row
}

// addon pads only its outer edge: pl-2 at the start, pr-2 at the end, as
// cn-input-group-addon-align-inline-*.
func addon(content func(), start bool) {
	pad := s.Padding(0, 8, 0, 0)
	if start {
		pad = s.Padding(0, 0, 0, 8)
	}
	e := ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(8), s.NoShrink(true), pad)
	e.Children(func() {
		inner := ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(8))
		inner.Children(content)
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
