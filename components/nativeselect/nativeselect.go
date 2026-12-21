// Package nativeselect is the shadcn/ui Native Select for MyGo: the
// platform's own select, for when the themed Select is overkill.
package nativeselect

import (
	s "github.com/egoist/mygo/style"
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

// Select draws a platform select choosing among options into selected.
func Select(selected *ui.Signal[string], options []string, p Props) ui.Element {
	tk := theme.TokensOf()
	w := p.Width
	if w == 0 {
		w = 200
	}
	attrs := []s.Attr{
		s.Width(w), s.Height(32), s.Radius(tk.Radius), s.FontSize(14),
		s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
	}
	if p.Disabled {
		attrs = append(attrs, s.Opacity(0.5))
	}
	e := ui.Select(selected, options).Style(attrs...)
	if p.Title != "" {
		e.Label(p.Title)
	}
	if p.Disabled {
		e.Disabled(true)
	}
	return e
}
