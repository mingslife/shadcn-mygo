// Package slider is the shadcn/ui Slider for MyGo: draggable thumbs on a
// track, bound to the caller's values between lo and hi.
package slider

import (
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/direction"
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

// Slider draws the track and thumb for value in [lo, hi]. Width comes from
// the caller.
func Slider(value *ui.Signal[float64], lo, hi float64, p Props) ui.Element {
	tk := theme.TokensOf()
	orient := ui.Horizontal
	if p.Vertical {
		orient = ui.Vertical
	}
	e := ui.SliderBase(value, lo, hi, ui.SliderOptions{Orientation: orient, Step: p.Step}).
		Style(s.Cursor(s.CursorPointer)).FocusRing(false)
	if p.Disabled {
		// Disabled halves the opacity itself.
		e.Disabled(true).Style(s.Cursor(s.CursorDefault))
	}
	if p.Vertical {
		// The padding maps presses onto the thumb's edge-aligned travel;
		// Draw still gets the full box for the track.
		e.Style(s.Width(20), s.Padding(thumb/2, 0, thumb/2, 0))
	} else {
		e.Style(s.Height(20), s.Padding(0, thumb/2, 0, thumb/2))
	}
	if p.Title != "" {
		e.Label(p.Title)
	}

	hovered := ui.NewSignal(false)
	pressed := ui.NewSignal(false)
	ring := ui.NewSignal(false)
	e.OnHover(hovered.Set)
	e.OnPress(pressed.Set)
	ui.Watch(func() bool {
		return !p.Disabled && (e.FocusVisible() || pressed.Get() || hovered.Get())
	}, func(on, _ bool) { ring.Set(on) })
	ui.Effect(func() {
		value.Get()
		ring.Get()
		e.Repaint()
	})

	rtl := direction.RTL()
	e.Draw(func(pt *ui.Painter, r ui.Rect) {
		v := value.Peek()
		showRing := ring.Peek()
		t := float32(max(0, min(1, (v-lo)/(hi-lo))))
		if p.Vertical {
			// The track spans the full height; the thumb travels edge to
			// edge, lo at the bottom.
			track := ui.Rect{X: r.X + r.W/2 - 2, Y: r.Y, W: 4, H: r.H}
			pt.Fill(track, tk.Muted, 2)
			cy := r.Y + r.H - thumb/2 - max(0, r.H-thumb)*t
			if t > 0 {
				pt.Fill(ui.Rect{X: track.X, Y: cy, W: track.W, H: track.Y + track.H - cy}, tk.Primary, 2)
			}
			drawThumb(pt, tk, r.X+r.W/2, cy, showRing)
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
		drawThumb(pt, tk, cx, r.Y+r.H/2, showRing)
	})
	return e
}

// drawThumb paints one nova thumb centered at (cx, cy): white fill, a 1px
// ring-colored border, and a 3px ring/50 wash while hovered or focused.
func drawThumb(pt *ui.Painter, tk *theme.Tokens, cx, cy float32, ring bool) {
	box := ui.Rect{X: cx - thumb/2, Y: cy - thumb/2, W: thumb, H: thumb}
	if ring {
		pt.FocusRing(ui.Rect{X: box.X - 1, Y: box.Y - 1, W: box.W + 2, H: box.H + 2}, 999)
	}
	pt.Fill(box, s.RGB(255, 255, 255), thumb/2)
	pt.Border(box, tk.Ring, 1, thumb/2)
}

// Multi draws a slider of several thumbs setting values in [lo, hi], as
// the docs' range (two values) and multiple-thumb sliders: the indicator
// spans the first to the last thumb. A press moves the nearest thumb,
// which the arrows then step; moving a thumb past a neighbor pushes it.
func Multi(values *ui.Signal[[]float64], lo, hi float64, p Props) ui.Element {
	tk := theme.TokensOf()
	e := ui.Box().Style(s.Height(20), s.Padding(0, thumb/2, 0, thumb/2), s.Cursor(s.CursorPointer)).Focusable().
		FocusRing(false).Role(ui.RoleSlider)
	if p.Title != "" {
		e.Label(p.Title)
	}
	if p.Disabled {
		e.Disabled(true).Style(s.Cursor(s.CursorDefault))
	}
	active := ui.NewSignal(0)
	step := p.Step
	if step <= 0 {
		step = (hi - lo) / 100
	}
	e.Range(lo, hi, func() float64 {
		vs := values.Get()
		if len(vs) == 0 {
			return lo
		}
		i := max(0, min(len(vs)-1, active.Get()))
		return vs[i]
	}).Step(step)
	rtl := direction.RTL()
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
		values.Update(func(vs []float64) []float64 {
			out := append([]float64(nil), vs...)
			out[i] = v
			for j := i - 1; j >= 0 && out[j] > v; j-- {
				out[j] = v
			}
			for j := i + 1; j < len(out) && out[j] < v; j++ {
				out[j] = v
			}
			return out
		})
	}
	if !p.Disabled {
		dragging := false
		size := e.Size()
		e.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerRelease || ev.Kind == ui.PointerCancel {
				dragging = false
				return
			}
			if (ev.Kind != ui.PointerPress && ev.Kind != ui.PointerMove) || ev.Button != 0 {
				return
			}
			if ev.Kind == ui.PointerMove && !dragging {
				return
			}
			vs := values.Peek()
			if len(vs) == 0 {
				return
			}
			w := size.Get().Width
			if w <= thumb {
				return
			}
			x := ev.X
			if ev.Kind == ui.PointerPress {
				// Keep the chosen thumb for the entire drag.
				best, bestD := 0, float32(math.MaxFloat32)
				for i, v := range vs {
					if d := float32(math.Abs(float64(posOf(v, w) - x))); d < bestD {
						best, bestD = i, d
					}
				}
				active.Set(best)
				dragging = true
			}
			best := active.Peek()
			if best >= len(vs) {
				dragging = false
				return
			}
			px := x
			if rtl {
				px = w - x
			}
			t := float64(max(0, min(1, (px-thumb/2)/(w-thumb))))
			set(best, lo+t*(hi-lo))
		})
		e.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods != 0 {
				return false
			}
			vs := values.Peek()
			if len(vs) == 0 {
				return false
			}
			i := max(0, min(len(vs)-1, active.Peek()))
			back, forth := ui.KeyLeft, ui.KeyRight
			if rtl {
				back, forth = forth, back
			}
			switch ev.Key {
			case back, ui.KeyDown:
				set(i, vs[i]-step)
			case forth, ui.KeyUp:
				set(i, vs[i]+step)
			case ui.KeyHome:
				set(i, lo)
			case ui.KeyEnd:
				set(i, hi)
			default:
				return false
			}
			return true
		})
	}

	hovered := ui.NewSignal(false)
	pressed := ui.NewSignal(false)
	ring := ui.NewSignal(false)
	e.OnHover(hovered.Set)
	e.OnPress(pressed.Set)
	ui.Watch(func() bool {
		return !p.Disabled && (e.FocusVisible() || pressed.Get() || hovered.Get())
	}, func(on, _ bool) { ring.Set(on) })
	ui.Effect(func() {
		values.Get()
		active.Get()
		ring.Get()
		e.Repaint()
	})
	e.Draw(func(pt *ui.Painter, r ui.Rect) {
		vs := values.Peek()
		if len(vs) == 0 {
			return
		}
		showRing := ring.Peek()
		act := active.Peek()
		// Padding is half a thumb on each side; the track spans the full box.
		track := ui.Rect{X: r.X + thumb/2, Y: r.Y + r.H/2 - 2, W: r.W - thumb, H: 4}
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
			drawThumb(pt, tk, r.X+posOf(v, r.W), r.Y+r.H/2, showRing && i == act)
		}
	})
	return e
}
