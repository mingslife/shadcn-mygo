// Package label is the shadcn/ui Label for MyGo: a text-sm font-medium
// caption for a control, dimmed when the control is disabled.
package label

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Props struct {
	// Disabled fades the label to 50%, as when its control is disabled.
	Disabled bool
}

// Label draws text as a control's label.
func Label(text string, p Props) ui.Element {
	tk := theme.TokensOf()
	e := ui.Text(text).Style(s.FontSize(14), s.FixedLineHeight(14), s.FontWeight(500), s.TextColor(tk.Foreground))
	if p.Disabled {
		e.Style(s.Opacity(0.5))
	}
	return e
}

// For binds a built label to its control, as HTML's label[for]: a click on
// the label focuses the control (or toggles a check box or switch), and
// assistive technology reads the label as the control's name. Call it once
// both are built, in either order.
func For(label, target ui.Element) {
	target.LabelledBy(label)
}
