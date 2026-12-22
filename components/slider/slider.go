// Package slider is the shadcn/ui Slider for MyGo: draggable thumbs on a
// track, bound to the caller's values between lo and hi.
package slider

import (
	"math"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Props struct {
	// Disabled fades the slider and stops it responding.
	Disabled bool
	// Title names the slider for assistive technology.
	Title string
	// Step snaps values to lo and multiples of step; 0 steps by a
	// hundredth of the range.
	Step float64
	// Vertical runs the track bottom (lo) to top (hi); give the element a
	// Height, as the docs' h-40.
	Vertical bool
}

// thumb is size-3: the nova thumb is 12px, white with a ring-colored border.
const thumb = 12

// Slider draws the track and thumb for *value in [lo, hi]. Width comes from
// the caller; Changed reports a new value.
func Slider(c *ui.Context, value *float64, lo, hi float64, p Props) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.SliderBase(c, value, lo, hi).
		Cursor(ui.CursorPointer).FocusRing(false)
	if p.Vertical {
		// The padding maps presses onto the thumb's edge-aligned travel;
		// Draw still gets the full box for the track.
		e.Vertical().Width(20).PaddingY(thumb / 2)
	} else {
		e.Height(20).PaddingX(thumb / 2)
	}
	if p.Step > 0 {
		e.Step(p.Step)
	}
	if p.Title != "" {
		e.Label(p.Title)
	}
	if p.Disabled {
		// Disabled halves the opacity itself.
		e.Disabled(true)
	}
	hovered := (e.Hovered() || e.Pressed() || e.FocusVisible()) && !p.Disabled
	rtl := c.Direction() == ui.RightToLeft
	e.Draw(func(pt *ui.Painter, r ui.Rect) {
		t := float32(max(0, min(1, (*value-lo)/(hi-lo))))
		if p.Vertical {
			// The track spans the full height; the thumb travels edge to
			// edge, lo at the bottom.
			track := ui.Rect{X: r.X + r.W/2 - 2, Y: r.Y, W: 4, H: r.H}
			pt.Fill(track, tk.Muted, 2)
			cy := r.Y + r.H - thumb/2 - max(0, r.H-thumb)*t
			if t > 0 {
				pt.Fill(ui.Rect{X: track.X, Y: cy, W: track.W, H: track.Y + track.H - cy}, tk.Primary, 2)
			}
			drawThumb(pt, tk, r.X+r.W/2, cy, hovered)
			return
		}
		// The track spans the full width, as cn-slider-track w-full; the thumb
		// travels edge to edge inside it, as thumbAlignment="edge".
		track := ui.Rect{X: r.X, Y: r.Y + r.H/2 - 2, W: r.W, H: 4}
		pt.Fill(track, tk.Muted, 2)
		cx := r.X + thumb/2 + max(0, r.W-thumb)*t
		if rtl {
			cx = r.X + r.W - thumb/2 - max(0, r.W-thumb)*t
			if t > 0 {
				pt.Fill(ui.Rect{X: cx, Y: track.Y, W: track.X + track.W - cx, H: track.H}, tk.Primary, 2)
			}
		} else if t > 0 {
			pt.Fill(ui.Rect{X: track.X, Y: track.Y, W: cx - r.X, H: track.H}, tk.Primary, 2)
		}
		drawThumb(pt, tk, cx, r.Y+r.H/2, hovered)
	})
	return e
}

// drawThumb paints one nova thumb centered at (cx, cy): white fill, a 1px
// ring-colored border, and a 3px ring/50 wash while hovered or focused.
func drawThumb(pt *ui.Painter, tk *theme.Tokens, cx, cy float32, ring bool) {
	box := ui.Rect{X: cx - thumb/2, Y: cy - thumb/2, W: thumb, H: thumb}
	if ring {
		pt.FocusRing(ui.Rect{X: box.X - 1, Y: box.Y - 1, W: box.W + 2, H: box.H + 2}, [4]float32{999, 999, 999, 999})
	}
	pt.Fill(box, ui.RGB(255, 255, 255), thumb/2)
	pt.Stroke(box, tk.Ring, thumb/2, 1)
}

// Multi draws a slider of several thumbs setting *values in [lo, hi], as
// the docs' range (two values) and multiple-thumb sliders: the indicator
// spans the first to the last thumb. A press moves the nearest thumb,
// which the arrows then step; thumbs stay between their neighbors.
func Multi(c *ui.Context, values *[]float64, lo, hi float64, p Props) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Box(c).Height(20).Focusable().
		Cursor(ui.CursorPointer).FocusRing(false).Role(ui.RoleSlider)
	if p.Title != "" {
		e.Label(p.Title)
	}
	if p.Disabled {
		e.Disabled(true)
	}
	vals := *values
	if len(vals) == 0 {
		return e
	}
	active := ui.Local(e, "active", func() int { return 0 })
	if *active >= len(vals) {
		*active = len(vals) - 1
	}
	e.Range(lo, hi, vals[*active])
	// size holds the last laid-out width: PointerPosition is relative to
	// the box, whose width the build cannot read of this frame.
	size := ui.Local(e, "size", func() float32 { return 0 })
	step := p.Step
	if step <= 0 {
		step = (hi - lo) / 100
	}
	rtl := c.Direction() == ui.RightToLeft
	posOf := func(v float64, w float32) float32 {
		t := float32(max(0, min(1, (v-lo)/(hi-lo))))
		x := thumb/2 + max(0, w-thumb)*t
		if rtl {
			x = w - x
		}
		return x
	}
	set := func(i int, v float64) {
		v = lo + math.Round((max(lo, min(hi, v))-lo)/step)*step
		// Trim the float dust of the step's multiples, as 0.1 steps add up.
		v, _ = strconv.ParseFloat(strconv.FormatFloat(v, 'f', 10, 64), 64)
		v = max(lo, min(hi, v))
		if i > 0 {
			v = max(v, vals[i-1])
		}
		if i < len(vals)-1 {
			v = min(v, vals[i+1])
		}
		vals[i] = v
	}
	if !p.Disabled && e.Pressed() && *size > thumb {
		if x, _, ok := e.PointerPosition(); ok {
			// The press takes the nearest thumb, then drags it.
			best, bestD := 0, float32(math.MaxFloat32)
			for i, v := range vals {
				if d := float32(math.Abs(float64(posOf(v, *size) - x))); d < bestD {
					best, bestD = i, d
				}
			}
			*active = best
			px := x
			if rtl {
				px = *size - x
			}
			t := float64(max(0, min(1, (px-thumb/2)/(*size-thumb))))
			set(best, lo+t*(hi-lo))
		}
	}
	if !p.Disabled {
		back, forth := ui.KeyLeft, ui.KeyRight
		if rtl {
			back, forth = forth, back
		}
		switch {
		case e.Shortcut(0, back), e.Shortcut(0, ui.KeyDown):
			set(*active, vals[*active]-step)
		case e.Shortcut(0, forth), e.Shortcut(0, ui.KeyUp):
			set(*active, vals[*active]+step)
		case e.Shortcut(0, ui.KeyHome):
			set(*active, lo)
		case e.Shortcut(0, ui.KeyEnd):
			set(*active, hi)
		}
	}
	hovered := (e.Hovered() || e.Pressed() || e.FocusVisible()) && !p.Disabled
	act := *active
	e.Draw(func(pt *ui.Painter, r ui.Rect) {
		*size = r.W
		vs := *values
		track := ui.Rect{X: r.X, Y: r.Y + r.H/2 - 2, W: r.W, H: 4}
		pt.Fill(track, tk.Muted, 2)
		// The indicator spans the outer thumbs.
		loX, hiX := posOf(vs[0], r.W), posOf(vs[0], r.W)
		for _, v := range vs {
			x := posOf(v, r.W)
			loX, hiX = min(loX, x), max(hiX, x)
		}
		if hiX > loX {
			pt.Fill(ui.Rect{X: r.X + loX, Y: track.Y, W: hiX - loX, H: track.H}, tk.Primary, 2)
		}
		for i, v := range vs {
			drawThumb(pt, tk, r.X+posOf(v, r.W), r.Y+r.H/2, hovered && i == act)
		}
	})
	return e
}
