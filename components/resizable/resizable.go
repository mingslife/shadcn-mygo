// Package resizable is the shadcn/ui Resizable for MyGo: two panes side by side
// or one above the other, with a divider the user drags between them. It is
// MyGo's split view (ui.SplitPercent), whose 1 DIP divider the pointer grabs
// with a wider band around it, and which the arrows move once it has the focus.
package resizable

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Orientation names the way the panes sit.
type Orientation int

const (
	// Horizontal puts them side by side, the divider moving across.
	Horizontal Orientation = iota
	// Vertical puts one above the other, the divider moving down.
	Vertical
)

// Group draws the two panes with a divider between them, the first taking
// percent of the room, as shadcn's panel group, and writes the share the user
// drags into it. A double click puts it back at 50, and the arrows move it once
// the divider has the keyboard focus.
//
//	rs.Group(c, &app.listPercent, rs.Horizontal, app.list, app.detail)
//
// The group fills the room it is given, so give it a size, as shadcn's panel
// group takes one from its parent.
func Group(c *ui.Context, percent *float32, o Orientation, first, second func()) ui.Element {
	var e ui.Element
	if o == Vertical {
		// Stacked, the split takes the room its parent gives with Grow, as the
		// split view's vertical example does.
		e = ui.SplitVerticalPercent(c, percent, first, second).Grow(1)
	} else {
		e = ui.SplitPercent(c, percent, first, second).Fill()
	}
	e.SplitReset(50)
	return e
}

// GroupWithHandle is Group with the optional shadcn grip painted on the
// actual divider. It leaves pointer and keyboard input to the split itself.
func GroupWithHandle(c *ui.Context, percent *float32, o Orientation, first, second func()) ui.Element {
	var pane ui.Element
	rtl := c.Direction() == ui.RightToLeft
	tk := theme.TokensOf(c)
	e := Group(c, percent, o, func() {
		pane = ui.Box(c).Fill()
		pane.Children(first)
	}, second)
	e.DrawOver(func(p *ui.Painter, r ui.Rect) {
		b := pane.LayoutBounds()
		if b.W <= 0 || b.H <= 0 {
			return
		}
		var grip ui.Rect
		if o == Vertical {
			grip = ui.Rect{X: r.X + (r.W-24)/2, Y: b.Y + b.H - 1.5, W: 24, H: 4}
		} else {
			x := b.X + b.W + .5
			if rtl {
				x = b.X - .5
			}
			grip = ui.Rect{X: x - 2, Y: r.Y + (r.H-24)/2, W: 4, H: 24}
		}
		p.Fill(grip, tk.Border, 2)
	})
	return e
}

// Pane draws one pane's box: a surface the content fills, so that a nested
// Group fills the pane too. The group's dividers are its own, so a pane draws
// no edge; wrap the group in a bordered, rounded box for shadcn's frame.
func Pane(c *ui.Context, content func()) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Column(c).FillWidth().FillHeight().Background(tk.Background)
	e.Children(content)
	return e
}

// HandleIcon is the grip shadcn draws in the middle of its handle: a short
// rounded bar, which a pane can draw beside the divider.
func HandleIcon(c *ui.Context, o Orientation) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Box(c).Size(4, 24).Radius(4).Background(tk.Border)
	if o == Vertical {
		e = ui.Box(c).Size(24, 4).Radius(4).Background(tk.Border)
	}
	return e
}
