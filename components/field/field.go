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
func Field(p Props, control func() ui.Element) ui.Element {
	tk := theme.TokensOf()
	outer := ui.Column().Style(s.Gap(6), s.Width(s.Fill))
	if p.Horizontal {
		outer = ui.Column().Style(s.Gap(6), s.Width(s.Fill))
	}
	outer.Children(func() {
		var lbl ui.Element
		if p.Label != "" {
			text := p.Label
			if p.Required {
				text += " *"
			}
			lbl = label.Label(text, label.Props{Disabled: p.Disabled})
		}
		var ctrl ui.Element
		ui.Column().Style(s.Gap(4), s.Width(s.Fill)).Children(func() { ctrl = control() })
		if lbl.Valid() && ctrl.Valid() {
			label.For(lbl, ctrl)
		}
		if p.Error != "" {
			ui.Text(p.Error).Style(s.FontSize(13), s.TextColor(tk.Destructive))
		} else if p.Description != "" {
			text := ui.Text(p.Description).Style(s.FontSize(13), s.TextColor(tk.MutedForeground))
			if p.Disabled {
				text.Style(ui.LiveOpacity(0.5))
			}
		}
	})
	return outer
}

// Group stacks fields with gap 16.
func Group(content func()) ui.Element {
	e := ui.Column().Style(s.Gap(16), s.Width(s.Fill))
	e.Children(content)
	return e
}

// Set stacks fields in a fieldset-like group with gap 16 and a legend.
func Set(legend string, content func()) ui.Element {
	return ui.Column().Style(s.Gap(16), s.Width(s.Fill)).Children(func() {
		if legend != "" {
			ui.Column().Style(s.Gap(1)).Children(func() {
				ui.Text(legend).Style(s.FontSize(16), s.FontWeight(500), s.TextColor(theme.TokensOf().Foreground))
			})
		}
		ui.Column().Style(s.Gap(16), s.Width(s.Fill)).Children(content)
	})
}
