// Package carousel is the shadcn/ui Carousel for MyGo: a clipped viewport
// whose slides glide between positions, with round arrow buttons stepping
// through them.
package carousel

import (
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Props configures the viewport and its arrows.
type Props struct {
	// Index is the slide (or window position) shown; the arrows keep it in
	// range [0, n-Visible].
	Index *ui.Signal[int]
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

// Carousel draws the viewport of slides, gliding 300 ms between positions.
// A press drags the track with the pointer, as Embla's swipe; letting go
// snaps to the nearest position, a flick carrying it one further.
func Carousel(p Props, slides []func()) ui.Element {
	w, h := p.size()
	last := positions(p, len(slides)) - 1
	cur := ui.NewMemo(func() int { return max(0, min(last, p.Index.Get())) })
	e := ui.Box().Style(style.Width(w), style.Height(h), style.Overflow(style.Clip), style.NoShrink(true))
	step := w / float32(p.visible())
	if p.Vertical {
		step = h / float32(p.visible())
	}
	dragging := ui.NewSignal(false)
	dragOffset := ui.NewSignal(float32(0))
	slide := ui.AnimateTo(func() float32 {
		return -float32(cur.Get()) * step
	}, ui.Animation{Duration: 300 * time.Millisecond, Ease: ui.EaseOut})

	var start, lastPos float32
	var lastT float64
	velocity := float32(0)
	e.OnPointer(func(ev ui.PointerEvent) {
		pos := ev.X
		if p.Vertical {
			pos = ev.Y
		}
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			dragging.Set(true)
			start, lastPos, lastT, velocity = pos, pos, ev.Time, 0
			dragOffset.Set(0)
		case ui.PointerMove:
			if !dragging.Peek() || ev.Button != 0 {
				return
			}
			if dt := ev.Time - lastT; dt > 0 {
				velocity = (pos - lastPos) / float32(dt) * 1000
			}
			lastPos, lastT = pos, ev.Time
			i := cur.Peek()
			off := pos - start
			// The track cannot be pulled past its ends.
			lo, hi := -float32(last-i)*step, float32(i)*step
			dragOffset.Set(max(lo, min(hi, off)))
		case ui.PointerRelease, ui.PointerCancel:
			if !dragging.Peek() {
				return
			}
			dragging.Set(false)
			if ev.Kind == ui.PointerRelease {
				// A flick (over ~300 DIP/s) carries the snap one position further.
				projected := dragOffset.Peek() + velocity*0.12
				delta := int(math.Round(float64(projected / step)))
				p.Index.Set(max(0, min(last, cur.Peek()-delta)))
			}
			dragOffset.Set(0)
		}
	})

	build := ui.Row
	if p.Vertical {
		build = ui.Column
	}
	e.Children(func() {
		track := build().Style(style.Position(style.Absolute), style.Gap(0))
		if p.Vertical {
			track.Style(style.Left(0), style.Top(func() style.Length { return style.Px(slide.Get() + dragOffset.Get()) }))
		} else {
			track.Style(style.Top(0), style.Left(func() style.Length { return style.Px(slide.Get() + dragOffset.Get()) }))
		}
		track.Children(func() {
			for _, slideFn := range slides {
				cell := ui.Column().Style(style.NoShrink(true))
				if p.Vertical {
					cell.Style(style.Width(w), style.Height(step))
				} else {
					cell.Style(style.Width(step), style.Height(h))
				}
				cell.Children(slideFn)
			}
		})
	})
	return e
}

// Prev draws the round outline arrow stepping back.
func Prev(p Props, n int) ui.Element {
	return arrow(p, n, false)
}

// Next draws the round outline arrow stepping on.
func Next(p Props, n int) ui.Element {
	return arrow(p, n, true)
}

func arrow(p Props, n int, forward bool) ui.Element {
	last := positions(p, n) - 1
	cur := ui.NewMemo(func() int { return max(0, min(last, p.Index.Get())) })
	atEdge := ui.NewMemo(func() bool {
		if p.Loop {
			return false
		}
		if forward {
			return p.Index.Get() >= last
		}
		return p.Index.Get() <= 0
	})
	label, icon := "Previous slide", chevronLeft
	if forward {
		label, icon = "Next slide", chevronRight
	}
	if p.Vertical {
		icon = chevronUp
		if forward {
			icon = chevronDown
		}
	}
	e := ui.ButtonBase().Style(
		style.Width(32), style.Height(32), style.Align(style.Center), style.Justify(style.Center),
		style.Radius(999), style.BorderWidth(1),
		style.BorderColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Input })),
		style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Background })),
		style.Cursor(style.CursorPointer), style.NoShrink(true),
		style.Hover(style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Muted }))),
		style.Disabled(style.Cursor(style.CursorDefault)),
	).FocusRing(false).Label(label)
	e.Disabled(atEdge)
	e.Children(func() {
		ui.Icon(icon).Style(style.FontSize(16), style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })))
	})
	e.OnClick(func() {
		if atEdge.Peek() {
			return
		}
		i := cur.Peek()
		if forward {
			i++
			if p.Loop && i > last {
				i = 0
			}
		} else {
			i--
			if p.Loop && i < 0 {
				i = last
			}
		}
		p.Index.Set(max(0, min(last, i)))
	})
	return e
}

var (
	chevronLeft  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m15 18-6-6 6-6"/></svg>`))
	chevronRight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
	chevronUp    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m18 15-6-6-6 6"/></svg>`))
	chevronDown  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))
)
