// Package slider is the shadcn/ui Slider for MyGo: a draggable thumb on a
// track, bound to the caller's float64 between lo and hi.
package slider

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Props struct {
	// Disabled fades the slider and stops it responding.
	Disabled bool
	// Title names the slider for assistive technology.
	Title string
}

const thumb = 16

// Slider draws the track and thumb for *value in [lo, hi]. Width comes from
// the caller; Changed reports a new value.
func Slider(c *ui.Context, value *float64, lo, hi float64, p Props) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.SliderBase(c, value, lo, hi).Height(20).PaddingX(thumb / 2).
		Cursor(ui.CursorPointer).FocusRing(false)
	if p.Title != "" {
		e.Label(p.Title)
	}
	if p.Disabled {
		e.Disabled(true).Opacity(0.5)
	}
	hovered := e.Hovered() || e.Pressed()
	e.Draw(func(pt *ui.Painter, r ui.Rect) {
		t := float32((*value - lo) / (hi - lo))
		inner := ui.Rect{X: r.X + thumb/2, Y: r.Y + r.H/2 - 2, W: r.W - thumb, H: 4}
		pt.Fill(inner, tk.Muted, 2)
		if t > 0 {
			filled := inner
			filled.W = inner.W * t
			pt.Fill(filled, tk.Primary, 2)
		}
		x := inner.X + inner.W*t - thumb/2
		box := ui.Rect{X: x, Y: r.Y + r.H/2 - thumb/2, W: thumb, H: thumb}
		if hovered && !p.Disabled {
			pt.FocusRing(ui.Rect{X: box.X - 1, Y: box.Y - 1, W: box.W + 2, H: box.H + 2}, [4]float32{999, 999, 999, 999})
		}
		pt.Fill(box, tk.Background, thumb/2)
		pt.Stroke(box, tk.Primary, thumb/2, 1.5)
	})
	return e
}
