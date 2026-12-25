// Package separator is the shadcn/ui Separator for MyGo: a 1px border-colored
// rule dividing content, across a row or a column.
package separator

import (
	s "github.com/egoist/mygo/style"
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
func Separator(orientation Orientation) ui.Element {
	tk := theme.TokensOf()
	e := ui.Box().Style(s.Background(tk.Border), s.NoShrink(true)).Role(ui.RoleSeparator)
	if orientation == Vertical {
		e.Style(s.Width(1), s.AlignSelf(s.Stretch))
	} else {
		// Fill width, not height: a percentage height in an auto-height column
		// resolves against the whole column and swallows it.
		e.Style(s.Height(1), s.Width(s.Fill))
	}
	return e
}
