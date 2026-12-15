// Package separator is the shadcn/ui Separator for MyGo: a 1px border-colored
// rule dividing content, across a row or a column.
package separator

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Orientation names the rule's own direction.
type Orientation int

const (
	Horizontal Orientation = iota
	Vertical
)

// Separator draws the rule: horizontal fills the width, vertical stretches
// to the row's height.
func Separator(c *ui.Context, orientation Orientation) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Box(c).Background(tk.Border).Role(ui.RoleSeparator).Shrink(0)
	if orientation == Vertical {
		e.Width(1).AlignSelf(ui.Stretch)
	} else {
		// FillWidth, not Fill: a percentage height in an auto-height column
		// resolves against the whole column and swallows it.
		e.Height(1).FillWidth()
	}
	return e
}
