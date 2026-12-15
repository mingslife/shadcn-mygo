// Package field is the shadcn/ui Field for MyGo: the labeled layout of a
// form control — label, control, description and error, with the label
// bound to the control so clicking it focuses (or toggles) it.
package field

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/label"
	"github.com/mingslife/shadcn-mygo/theme"
)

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
// input.Input's element, which the label is bound to.
func Field(c *ui.Context, p Props, control func() ui.Element) ui.Element {
	tk := theme.TokensOf(c)
	outer := ui.Column(c).Gap(6).FillWidth()
	if p.Horizontal {
		outer = ui.Column(c).Gap(6).FillWidth()
	}
	outer.Children(func() {
		var lbl ui.Element
		if p.Label != "" {
			text := p.Label
			if p.Required {
				text += " *"
			}
			lbl = label.Label(c, text, label.Props{Disabled: p.Disabled})
		}
		var ctrl ui.Element
		ui.Column(c).Gap(4).FillWidth().Children(func() { ctrl = control() })
		if lbl.Valid() && ctrl.Valid() {
			label.For(lbl, ctrl)
		}
		if p.Error != "" {
			ui.Text(c, p.Error).FontSize(13).TextColor(tk.Destructive)
		} else if p.Description != "" {
			text := ui.Text(c, p.Description).FontSize(13).TextColor(tk.MutedForeground)
			if p.Disabled {
				text.Opacity(0.5)
			}
		}
	})
	return outer
}

// Group stacks fields with gap 16.
func Group(c *ui.Context, content func()) ui.Element {
	e := ui.Column(c).Gap(16).FillWidth()
	e.Children(content)
	return e
}

// Set stacks fields in a fieldset-like group with gap 16 and a legend.
func Set(c *ui.Context, legend string, content func()) ui.Element {
	return ui.Column(c).Gap(16).FillWidth().Children(func() {
		if legend != "" {
			ui.Column(c).Gap(1).Children(func() {
				ui.Text(c, legend).FontSize(16).FontWeight(500).TextColor(theme.TokensOf(c).Foreground)
			})
		}
		ui.Column(c).Gap(16).FillWidth().Children(content)
	})
}
