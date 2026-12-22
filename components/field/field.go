// Package field is the shadcn/ui Field for MyGo: the labeled layout of a
// form control — label, control, description and error, with the label
// bound to the control so clicking it focuses (or toggles) it.
package field

import (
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
func Field(c *ui.Context, p Props, control func() ui.Element) ui.Element {
	direction := Vertical
	if p.Horizontal {
		direction = Horizontal
	}
	outer := root(c, direction)
	if p.Error != "" {
		outer.TextColor(theme.TokensOf(c).Destructive)
	}
	if p.Horizontal && p.Description == "" && p.Error == "" {
		outer.AlignItems(ui.Center)
	}
	outer.Children(func() {
		var lbl ui.Element
		if p.Label != "" {
			text := p.Label
			if p.Required {
				text += " *"
			}
			lbl = Label(c, text, p.Disabled)
			if p.Error != "" {
				lbl.TextColor(theme.TokensOf(c).Destructive)
			}
		}
		var ctrl ui.Element
		body := ui.Column(c).Gap(6).MinWidth(0)
		if p.Horizontal {
			body.Grow(1)
		} else {
			body.FillWidth()
		}
		body.Children(func() {
			ui.Column(c).Gap(4).FillWidth().Children(func() { ctrl = control() })
			if p.Error != "" {
				err := Error(c, p.Error)
				if ctrl.Valid() {
					ctrl.Invalid(true).ErrorMessage(err)
				}
			} else if p.Description != "" {
				desc := Description(c, p.Description, p.Disabled)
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

func root(c *ui.Context, orientation Orientation) ui.Element {
	if orientation == Horizontal {
		return ui.Row(c).Gap(8).AlignItems(ui.Start).FillWidth().Role(ui.RoleGroup)
	}
	return ui.Column(c).Gap(6).FillWidth().Role(ui.RoleGroup)
}

// Root is a composable field layout. Bind a Label to its control explicitly
// with label.For, and associate Description or Error with the control using
// DescribedBy or Invalid(true).ErrorMessage respectively.
func Root(c *ui.Context, orientation Orientation, content func()) ui.Element {
	e := root(c, orientation)
	e.Children(content)
	return e
}

// Content groups a field's label, description or other content. In a
// horizontal Root it takes the remaining width.
func Content(c *ui.Context, content func()) ui.Element {
	e := ui.Column(c).Gap(4).Grow(1).MinWidth(0)
	e.Children(content)
	return e
}

// Label draws a caption. Use label.For with the returned element and control.
func Label(c *ui.Context, text string, disabled bool) ui.Element {
	return label.Label(c, text, label.Props{Disabled: disabled})
}

// Title is a visual caption, not an interactive label.
func Title(c *ui.Context, text string) ui.Element {
	return ui.Text(c, text).FontSize(14).FontWeight(500).TextColor(theme.TokensOf(c).Foreground)
}

// Description draws helper text; it is not automatically bound in Root.
func Description(c *ui.Context, text string, disabled bool) ui.Element {
	e := ui.Text(c, text).FontSize(13).TextColor(theme.TokensOf(c).MutedForeground)
	if disabled {
		e.Opacity(0.5)
	}
	return e
}

// Error draws an alert for a nonempty message. An empty message draws nothing
// and returns an invalid element.
func Error(c *ui.Context, text string) ui.Element {
	if text == "" {
		return ui.Element{}
	}
	return ui.Text(c, text).FontSize(13).TextColor(theme.TokensOf(c).Destructive).Role(ui.RoleAlert)
}

// Legend draws the visual heading for a Set or other grouping.
func Legend(c *ui.Context, text string) ui.Element {
	return ui.Text(c, text).FontSize(16).FontWeight(500).TextColor(theme.TokensOf(c).Foreground)
}

// Separator draws a decorative rule, optionally with a centered caption.
func Separator(c *ui.Context, text string) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Row(c).Gap(8).AlignItems(ui.Center).FillWidth()
	e.Children(func() {
		ui.Box(c).Height(1).Grow(1).Background(tk.Border)
		if text != "" {
			ui.Text(c, text).FontSize(13).TextColor(tk.MutedForeground)
			ui.Box(c).Height(1).Grow(1).Background(tk.Border)
		}
	})
	return e
}

// Group stacks fields with gap 16.
func Group(c *ui.Context, content func()) ui.Element {
	e := ui.Column(c).Gap(16).FillWidth()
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
func SetWith(c *ui.Context, p SetProps, content func()) ui.Element {
	e := ui.Column(c).Gap(16).FillWidth().Role(ui.RoleGroup).Label(p.Legend)
	e.Children(func() {
		if p.Legend != "" || p.Description != "" {
			header := ui.Column(c).FillWidth().Gap(4)
			if p.Label {
				header.Gap(6)
			}
			header.Children(func() {
				if p.Legend != "" {
					if p.Label {
						Title(c, p.Legend).FixedLineHeight(20)
					} else {
						Legend(c, p.Legend).FixedLineHeight(24)
					}
				}
				if p.Description != "" {
					desc := ui.Text(c, p.Description).FontSize(14).FontWeight(400).LineHeight(1.5).
						TextColor(theme.TokensOf(c).MutedForeground)
					e.DescribedBy(desc)
				}
			})
		}
		if content != nil {
			ui.Column(c).Gap(16).FillWidth().Children(content)
		}
	})
	return e
}

// Set stacks fields in a fieldset-like group with gap 16 and a legend.
func Set(c *ui.Context, legend string, content func()) ui.Element {
	return ui.Column(c).Gap(16).FillWidth().Role(ui.RoleGroup).Label(legend).Children(func() {
		if legend != "" {
			ui.Column(c).Gap(1).Children(func() {
				Legend(c, legend)
			})
		}
		ui.Column(c).Gap(16).FillWidth().Children(content)
	})
}
