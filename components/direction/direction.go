// Package direction is the shadcn/ui Direction for MyGo: it lays a subtree out
// left to right or right to left, whatever the window's own direction, as
// shadcn's DirectionProvider. MyGo reads its direction in the view, so the
// package also names which way a subtree goes for the widgets drawn inside it.
package direction

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Left is the direction `Direction` uses, spelled for a view's state.
type Dir = ui.Direction

// LeftToRight and RightToLeft mirror ui's own names.
const (
	LeftToRight = ui.LeftToRight
	RightToLeft = ui.RightToLeft
)

// Provider lays content out in d and builds it, as DirectionProvider does: what
// is inside inherits the direction, popups attached to it included.
//
//	dir.Provider(c, dir.RightToLeft, func() { app.render(c) })
func Provider(d Dir, content func()) ui.Element {
	e := ui.Column().Style(s.NoShrink(true))
	e.Direction(d)
	e.Children(content)
	return e
}

// Of returns the direction the elements built now go: the provider's around
// them, or the window's.
func Of() Dir { c := ui.Current(); return c.Direction() }

// RTL reports whether those elements go right to left.
func RTL() bool { c := ui.Current(); return c.Direction() == ui.RightToLeft }
