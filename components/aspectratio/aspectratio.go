// Package aspectratio is the shadcn/ui Aspect Ratio for MyGo: a box whose
// height follows its width by a ratio, for media that must not leave its shape.
package aspectratio

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Box draws a full-width box of the ratio (width over height: 16/9, 1 for a
// square, 9/16 for a portrait), and builds content inside it.
func Box(ratio float32, content func()) ui.Element {
	tk := theme.TokensOf()
	if ratio <= 0 {
		ratio = 16.0 / 9.0
	}
	e := ui.Box().Style(s.Width(s.Fill), s.AspectRatio(ratio), s.Radius(tk.Radius), s.Background(tk.Muted), s.Overflow(s.Clip))
	e.Children(content)
	return e
}
