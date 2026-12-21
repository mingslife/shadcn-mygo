// Package resizable is the shadcn/ui Resizable for MyGo: two panes side by side
// or one above the other, with a divider the user drags between them. It is
// MyGo's split view (ui.SplitPercent), whose 1 DIP divider the pointer grabs
// with a wider band around it, and which the arrows move once it has the focus.
package resizable

import (
	s "github.com/egoist/mygo/style"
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
// The group fills the room it is given, so give it a size, as shadcn's panel
// group takes one from its parent.
func Group(percent *ui.Signal[float32], o Orientation, first, second func()) ui.Element {
	if o == Vertical {
		// Stacked, the split takes the room its parent gives with Grow, as the
		// split view's vertical example does.
		return ui.SplitVerticalPercent(percent, first, second).Reset(50).Style(s.Grow(1))
	}
	return ui.SplitPercent(percent, first, second).Reset(50).Style(s.Width(s.Fill), s.Height(s.Fill))
}

// Pane draws one pane's box: a surface the content fills, so that a nested
// Group fills the pane too. The group's dividers are its own, so a pane draws
// no edge; wrap the group in a bordered, rounded box for shadcn's frame.
func Pane(content func()) ui.Element {
	e := ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Background })),
	)
	e.Children(content)
	return e
}

// HandleIcon is the grip shadcn draws in the middle of its handle: a short
// rounded bar, which a pane can draw beside the divider.
func HandleIcon(o Orientation) ui.Element {
	bg := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })
	if o == Vertical {
		return ui.Box().Style(s.Width(24), s.Height(4), s.Radius(4), s.Background(bg))
	}
	return ui.Box().Style(s.Width(4), s.Height(24), s.Radius(4), s.Background(bg))
}
