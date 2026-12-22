// Package scrollarea is the shadcn/ui Scroll Area for MyGo: a bounded
// region that scrolls its content with the theme's thin scrollbar.
package scrollarea

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Props struct {
	// Height caps the region; the content scrolls past it.
	Height float32
	// Width caps the region horizontally, 0 for the parent's width.
	Width float32
	// Horizontal scrolls a row sideways instead of scrolling vertically.
	Horizontal bool
}

// ScrollArea draws the scrolling region; build the content inside content.
func ScrollArea(c *ui.Context, p Props, content func()) ui.Element {
	tk := theme.TokensOf(c)
	var e ui.Element
	if p.Horizontal {
		e = ui.ScrollHorizontal(c).Radius(tk.Radius)
	} else {
		e = ui.Scroll(c).Radius(tk.Radius)
	}
	e.Focusable()
	if p.Height > 0 {
		e.Height(p.Height)
	}
	if p.Width > 0 {
		e.Width(p.Width)
	} else {
		e.FillWidth()
	}
	e.Children(content)
	return e
}
