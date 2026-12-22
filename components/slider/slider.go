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
	e := ui.SliderBase(c, value, lo, hi).Height(20).
		Cursor(ui.CursorPointer).FocusRing(false)
	if p.Title != "" {
		e.Label(p.Title)
	}
	if p.Disabled {
		// Disabled halves the opacity itself.
		e.Disabled(true)
	}
	hovered := e.Hovered() || e.Pressed()
	e.Draw(func(pt *ui.Painter, r ui.Rect) {
		t := float32(max(0, min(1, (*value-lo)/(hi-lo))))
		// The track spans the full width, as cn-slider-track w-full; the thumb
		// travels edge to edge inside it, as thumbAlignment="edge".
		track := ui.Rect{X: r.X, Y: r.Y + r.H/2 - 2, W: r.W, H: 4}
		pt.Fill(track, tk.Muted, 2)
		cx := r.X + thumb/2 + max(0, r.W-thumb)*t
		if t > 0 {
			pt.Fill(ui.Rect{X: track.X, Y: track.Y, W: cx - r.X, H: track.H}, tk.Primary, 2)
		}
		box := ui.Rect{X: cx - thumb/2, Y: r.Y + r.H/2 - thumb/2, W: thumb, H: thumb}
		if hovered && !p.Disabled {
			pt.FocusRing(ui.Rect{X: box.X - 1, Y: box.Y - 1, W: box.W + 2, H: box.H + 2}, [4]float32{999, 999, 999, 999})
		}
		pt.Fill(box, tk.Background, thumb/2)
		pt.Stroke(box, tk.Primary, thumb/2, 1.5)
	})
	return e
}
