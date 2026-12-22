// Package carousel is the shadcn/ui Carousel for MyGo: a clipped viewport
// whose slides glide between positions, with round arrow buttons stepping
// through them — the Embla-shaped API in immediate mode.
package carousel

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Props configures the viewport and its arrows.
type Props struct {
	// Index is the slide (or window position) shown; the arrows keep it in
	// range [0, n-Visible].
	Index *int
	// Width and Height size the viewport; 0 uses 320×180.
	Width, Height float32
	// Visible is how many slides fit in the viewport (basis-1/N); 0 means 1.
	Visible int
	// Vertical glides the slides top to bottom, as orientation="vertical";
	// the step is Height/Visible.
	Vertical bool
	// Loop wraps the arrows past the ends, as opts.loop.
	Loop bool
}

func (p Props) size() (float32, float32) {
	w, h := p.Width, p.Height
	if w == 0 {
		w = 320
	}
	if h == 0 {
		h = 180
	}
	return w, h
}

func (p Props) visible() int {
	if p.Visible <= 0 {
		return 1
	}
	return p.Visible
}

// positions is how many stops the arrows step through, as Embla's
// scrollSnapList: one per slide when a slide fills the viewport.
func positions(p Props, n int) int {
	if m := n - p.visible() + 1; m > 1 {
		return m
	}
	return 1
}

// drag is a viewport's swipe in progress: how far the pointer has pulled the
// track from the shown position, and how fast it moves, for the fling.
type drag struct {
	active   bool
	offset   float32
	velocity float32
}

// Carousel draws the viewport of slides, gliding 300 ms between positions.
// A press drags the track with the pointer, as Embla's swipe; letting go
// snaps to the nearest position, a flick carrying it one further.
func Carousel(c *ui.Context, p Props, slides []func()) ui.Element {
	w, h := p.size()
	last := positions(p, len(slides)) - 1
	if *p.Index < 0 {
		*p.Index = 0
	}
	if *p.Index > last {
		*p.Index = last
	}
	e := ui.Box(c).Width(w).Height(h).Clip().Shrink(0)
	step := w / float32(p.visible())
	build := ui.Row
	if p.Vertical {
		step = h / float32(p.visible())
		build = ui.Column
	}
	st := ui.Local(e, "drag", func() drag { return drag{} })
	if dx, dy, moved := e.Dragged(); moved {
		delta, v := dx, 0.0
		if p.Vertical {
			delta = dy
		}
		vx, vy := e.DragVelocity()
		v = float64(vx)
		if p.Vertical {
			v = float64(vy)
		}
		st.active = true
		st.offset += delta
		st.velocity = float32(v)
		// The track cannot be pulled past its ends.
		lo, hi := -float32(last-*p.Index)*step, float32(*p.Index)*step
		st.offset = max(lo, min(hi, st.offset))
	}
	if st.active && !e.Pressed() {
		// A flick (over ~300 DIP/s) carries the snap one position further.
		projected := st.offset + st.velocity*0.12
		*p.Index -= int(math.Round(float64(projected / step)))
		*p.Index = max(0, min(last, *p.Index))
		st.active, st.offset, st.velocity = false, 0, 0
	}
	target := -float32(*p.Index) * step
	offset := target
	if st.active {
		offset = target + st.offset
	} else {
		offset = e.AnimateTo("slide", target, ui.Animation{
			Duration: 300 * time.Millisecond,
		})
	}
	e.Children(func() {
		track := build(c).Gap(0).Absolute()
		if p.Vertical {
			track.Left(0).Top(offset)
		} else {
			track.Left(offset).Top(0)
		}
		track.Children(func() {
			for _, s := range slides {
				cell := ui.Column(c).Shrink(0)
				if p.Vertical {
					cell.Width(w).Height(step)
				} else {
					cell.Width(step).Height(h)
				}
				cell.Children(s)
			}
		})
	})
	return e
}

// Prev draws the round outline arrow stepping back; edge reports the click.
func Prev(c *ui.Context, p Props, n int) (ui.Element, bool) {
	return arrow(c, p, n, false)
}

// Next draws the round outline arrow stepping on; edge reports the click.
func Next(c *ui.Context, p Props, n int) (ui.Element, bool) {
	return arrow(c, p, n, true)
}

func arrow(c *ui.Context, p Props, n int, forward bool) (ui.Element, bool) {
	tk := theme.TokensOf(c)
	last := positions(p, n) - 1
	atEdge := *p.Index <= 0
	label, icon := "Previous slide", chevronLeft
	if forward {
		atEdge = *p.Index >= last
		label, icon = "Next slide", chevronRight
	}
	if p.Loop {
		atEdge = false
	}
	if p.Vertical {
		icon = chevronUp
		if forward {
			icon = chevronDown
		}
	}
	e := ui.ButtonBase(c).Size(32, 32).Center().Radius(999).
		Border(1, tk.Input).Background(tk.Background).
		Cursor(ui.CursorPointer).FocusRing(false).Shrink(0).Label(label)
	if e.Hovered() && !atEdge {
		e.Background(tk.Muted)
	}
	if atEdge {
		// Disabled halves the opacity itself.
		e.Disabled(true)
	}
	e.Children(func() {
		ui.Icon(c, icon).FontSize(16).TextColor(tk.Foreground)
	})
	if e.Clicked() && !atEdge {
		if forward {
			*p.Index++
			if p.Loop && *p.Index > last {
				*p.Index = 0
			}
		} else {
			*p.Index--
			if p.Loop && *p.Index < 0 {
				*p.Index = last
			}
		}
		return e, true
	}
	return e, false
}

var (
	chevronLeft  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m15 18-6-6 6-6"/></svg>`))
	chevronRight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
	chevronUp    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m18 15-6-6-6 6"/></svg>`))
	chevronDown  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))
)
