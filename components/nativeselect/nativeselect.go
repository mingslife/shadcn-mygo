// Package nativeselect is the shadcn/ui Native Select for MyGo: the
// platform's own select, for when the themed Select is overkill.
package nativeselect

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Props struct {
	// Width sets the control width; 0 uses 200.
	Width float32
	// Disabled fades it and stops it responding.
	Disabled bool
	// Title names it for assistive technology.
	Title string
}

// Select draws a platform select choosing among options into *selected.
func Select(c *ui.Context, selected *string, options []string, p Props) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Select(c, selected, options)
	w := p.Width
	if w == 0 {
		w = 200
	}
	e.Width(w).Height(32).Radius(tk.Radius).FontSize(14).TextColor(tk.Foreground)
	if p.Title != "" {
		e.Label(p.Title)
	}
	if p.Disabled {
		e.Disabled(true).Opacity(0.5)
	}
	return e
}
