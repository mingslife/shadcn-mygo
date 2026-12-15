// Package avatar is the shadcn/ui Avatar for MyGo: a circular image with a
// muted fallback showing initials when the image is absent.
package avatar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Size int

const (
	Default Size = iota
	Small
	Large
)

type Props struct {
	// Size picks the circle: 32 (default), 24 (Small) or 40 (Large).
	Size Size
	// Image draws a picture (a *ui.Bitmap or *ui.SVG) filling the circle.
	Image ui.ImageSource
	// Fallback shows centered initials when Image is nil.
	Fallback string
}

// Avatar draws the circle.
func Avatar(c *ui.Context, p Props) ui.Element {
	tk := theme.TokensOf(c)
	box := float32(32)
	switch p.Size {
	case Small:
		box = 24
	case Large:
		box = 40
	}
	e := ui.Box(c).Size(box, box).Radius(999).Clip().
		Background(tk.Muted).Center().Shrink(0)
	e.Children(func() {
		if p.Image != nil {
			ui.Image(c, p.Image).Size(box, box)
		} else if p.Fallback != "" {
			ui.Text(c, p.Fallback).FontSize(box * 0.4).FontWeight(500).
				TextColor(tk.MutedForeground)
		}
	})
	return e
}
