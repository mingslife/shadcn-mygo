// Package field is the shadcn/ui Field for MyGo: the labeled layout of a
// form control — label, control, description and error, with the label
// bound to the control so clicking it focuses (or toggles) it.
package field

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/label"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Orientation controls the direction of a Field root.
type Orientation int

const (
	Vertical Orientation = iota
	Horizontal
)

// Responsive selects an orientation for a measured container width in DIPs.
// The caller supplies and updates the width and breakpoint; this is not an
// automatic container query.
func Responsive(width, breakpoint float32) Orientation {
	if breakpoint > 0 && width >= breakpoint {
		return Horizontal
	}
	return Vertical
}

type Props struct {
	// Label captions the control; empty skips it.
	Label string
	// Description is muted helper text below the control.
	Description string
	// Error, when set, replaces the description in the destructive color,
	// as field data-invalid=true.
	Error string
	// Required marks the label with an asterisk.
	Required bool
	// Horizontal places the label beside the control instead of above it.
	Horizontal bool
	// Disabled dims the label and description.
	Disabled bool
}

// Field draws the labeled control; control builds and returns the input, as
// input.Input's element, which the label is bound to. Required is a visual
// marker only, and Disabled does not disable the control: configure the
// control itself as needed.
func Field(p Props, control func() ui.Element) ui.Element {
	direction := Vertical
	if p.Horizontal {
		direction = Horizontal
	}
	outer := root(direction)
	if p.Horizontal && p.Description == "" && p.Error == "" {
		outer.Style(s.Align(s.Center))
	}
	outer.Children(func() {
		var lbl ui.Element
		if p.Label != "" {
			text := p.Label
			if p.Required {
				text += " *"
			}
			lbl = Label(text, p.Disabled)
		}
		var ctrl ui.Element
		bodyAttrs := []s.Attr{s.Gap(6), s.MinWidth(0)}
		if p.Horizontal {
			bodyAttrs = append(bodyAttrs, s.Grow(1))
		} else {
			bodyAttrs = append(bodyAttrs, s.Width(s.Fill))
		}
		body := ui.Column().Style(bodyAttrs...)
		body.Children(func() {
			ui.Column().Style(s.Gap(4), s.Width(s.Fill)).Children(func() { ctrl = control() })
			if p.Error != "" {
				err := Error(p.Error)
				if ctrl.Valid() {
					ctrl.Invalid(true).ErrorMessage(err)
				}
			} else if p.Description != "" {
				desc := Description(p.Description, p.Disabled)
				if ctrl.Valid() {
					ctrl.DescribedBy(desc)
				}
			}
		})
		if lbl.Valid() && ctrl.Valid() {
			label.For(lbl, ctrl)
		}
	})
	return outer
}

func root(orientation Orientation) ui.Element {
	if orientation == Horizontal {
		return ui.Row().Style(s.Gap(8), s.Align(s.Start), s.Width(s.Fill)).Role(ui.RoleGroup)
	}
	return ui.Column().Style(s.Gap(6), s.Width(s.Fill)).Role(ui.RoleGroup)
}

// Root is a composable field layout. Bind a Label to its control explicitly
// with label.For, and associate Description or Error with the control using
// DescribedBy or Invalid(true).ErrorMessage respectively.
func Root(orientation Orientation, content func()) ui.Element {
	e := root(orientation)
	e.Children(content)
	return e
}

// Content groups a field's label, description or other content. In a
// horizontal Root it takes the remaining width.
func Content(content func()) ui.Element {
	e := ui.Column().Style(s.Gap(4), s.Grow(1), s.MinWidth(0))
	e.Children(content)
	return e
}

// Label draws a caption. Use label.For with the returned element and control.
func Label(text string, disabled bool) ui.Element {
	return label.Label(text, label.Props{Disabled: disabled})
}

// Title is a visual caption, not an interactive label.
func Title(text string) ui.Element {
	return ui.Text(text).Style(
		s.FontSize(14),
		s.FontWeight(500),
		s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
	)
}

// Description draws helper text; it is not automatically bound in Root.
func Description(text string, disabled bool) ui.Element {
	attrs := []s.Attr{
		s.FontSize(13),
		s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
	}
	if disabled {
		attrs = append(attrs, s.Opacity(0.5))
	}
	return ui.Text(text).Style(attrs...)
}

// Error draws an alert for a nonempty message. An empty message draws nothing
// and returns an invalid element.
func Error(text string) ui.Element {
	if text == "" {
		return ui.Element{}
	}
	return ui.Text(text).Style(
		s.FontSize(13),
		s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Destructive })),
	).Role(ui.RoleAlert)
}

// Legend draws the visual heading for a Set or other grouping.
func Legend(text string) ui.Element {
	return ui.Text(text).Style(
		s.FontSize(16),
		s.FontWeight(500),
		s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
	)
}

// Separator draws a decorative rule, optionally with a centered caption.
func Separator(text string) ui.Element {
	border := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })
	e := ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Width(s.Fill))
	e.Children(func() {
		ui.Box().Style(s.Height(1), s.Grow(1), s.Background(border))
		if text != "" {
			ui.Text(text).Style(
				s.FontSize(13),
				s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
			)
			ui.Box().Style(s.Height(1), s.Grow(1), s.Background(border))
		}
	})
	return e
}

// Group stacks fields with gap 16.
func Group(content func()) ui.Element {
	e := ui.Column().Style(s.Gap(16), s.Width(s.Fill))
	e.Children(content)
	return e
}

// SetProps describes a field set's heading and optional supporting text.
type SetProps struct {
	Legend      string
	Description string
	// Label uses the smaller label-sized legend.
	Label bool
}

// SetWith groups fields beneath a heading and its associated description.
func SetWith(p SetProps, content func()) ui.Element {
	e := ui.Column().Style(s.Gap(16), s.Width(s.Fill)).Role(ui.RoleGroup).Label(p.Legend)
	e.Children(func() {
		if p.Legend != "" || p.Description != "" {
			gap := float32(4)
			if p.Label {
				gap = 6
			}
			header := ui.Column().Style(s.Width(s.Fill), s.Gap(gap))
			header.Children(func() {
				if p.Legend != "" {
					if p.Label {
						Title(p.Legend).Style(s.FixedLineHeight(20))
					} else {
						Legend(p.Legend).Style(s.FixedLineHeight(24))
					}
				}
				if p.Description != "" {
					desc := ui.Text(p.Description).Style(
						s.FontSize(14),
						s.FontWeight(400),
						s.LineHeight(1.5),
						s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
					)
					e.DescribedBy(desc)
				}
			})
		}
		if content != nil {
			ui.Column().Style(s.Gap(16), s.Width(s.Fill)).Children(content)
		}
	})
	return e
}

// Set stacks fields in a fieldset-like group with gap 16 and a legend.
func Set(legend string, content func()) ui.Element {
	return ui.Column().Style(s.Gap(16), s.Width(s.Fill)).Role(ui.RoleGroup).Label(legend).Children(func() {
		if legend != "" {
			ui.Column().Style(s.Gap(1)).Children(func() {
				Legend(legend)
			})
		}
		ui.Column().Style(s.Gap(16), s.Width(s.Fill)).Children(content)
	})
}
