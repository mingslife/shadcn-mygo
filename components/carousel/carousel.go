// Package carousel is the shadcn/ui Carousel for MyGo: a clipped viewport of
// slides that glides to the indexed one on a spring, with Prev / Next outline
// buttons around it and pointer drag that snaps on release.
package carousel

import (
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	btn "github.com/mingslife/shadcn-mygo/components/button"
)

// Props configures the viewport and its shared slide index. Pass the same
// Props to Carousel, Prev and Next so the buttons drive the same index.
type Props struct {
	// Index is the shown slide (0..n-1). Required for Prev/Next or drag to
	// move it; nil stays on slide 0.
	Index *ui.Signal[int]
	// Vertical stacks the slides top to bottom and rotates the arrows 90°.
	Vertical bool
	// Width and Height size the viewport (default 320×200).
	Width, Height float32
	// SlideSize is one slide's extent along the carousel axis, as CSS
	// basis-1/2 or basis-1/3. 0 fits one slide to the viewport.
	SlideSize float32
	// Loop wraps Prev from the first slide to the last and Next from the
	// last back to the first.
	Loop bool
}

var (
	arrowLeft  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m12 19-7-7 7-7"/><path d="M19 12H5"/></svg>`))
	arrowRight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/><path d="m12 5 7 7-7 7"/></svg>`))
	arrowUp    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m5 12 7-7 7 7"/><path d="M12 19V5"/></svg>`))
	arrowDown  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 5v14"/><path d="m19 12-7 7-7-7"/></svg>`))
)

// Carousel draws the viewport with each slide built by its slice entry.
func Carousel(p Props, slides []func()) ui.Element {
	w, h := p.Width, p.Height
	if w <= 0 {
		w = 320
	}
	if h <= 0 {
		h = 200
	}
	if p.Index == nil {
		p.Index = ui.NewSignal(0)
	}
	n := len(slides)
	last := max(0, n-1)
	clampedIdx := func() int { return max(0, min(last, p.Index.Get())) }
	clampedPeek := func() int { return max(0, min(last, p.Index.Peek())) }
	step := p.SlideSize
	if step <= 0 {
		if p.Vertical {
			step = h
		} else {
			step = w
		}
	}
	build := ui.Row
	if p.Vertical {
		build = ui.Column
	}

	c := ui.Current()
	dragging := ui.NewSignal(false)
	dragOffset := ui.NewSignal(float32(0))
	var startPos, lastPos, velocity float32
	var lastTime time.Time
	var moves int

	glide := ui.AnimateTo(func() float32 {
		return -float32(clampedIdx()) * step
	}, ui.Animation{
		Duration: 300 * time.Millisecond,
	})

	offsetFn := func() style.Length {
		if dragging.Get() {
			return style.Px(-float32(clampedIdx())*step + dragOffset.Get())
		}
		return style.Px(glide.Get())
	}

	e := ui.Box().Style(style.Width(w), style.Height(h), style.Overflow(style.Clip), style.NoShrink(true))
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
			startPos = pos
			lastPos = pos
			velocity = 0
			moves = 0
			lastTime = c.Now()
			dragging.Set(true)
			dragOffset.Set(0)
		case ui.PointerMove:
			if !dragging.Peek() {
				return
			}
			now := c.Now()
			moves++
			if moves >= 2 {
				if dt := now.Sub(lastTime).Seconds(); dt >= 0.005 {
					velocity = float32(float64(pos-lastPos) / dt)
				}
			}
			lastPos = pos
			lastTime = now
			curIdx := clampedPeek()
			lo, hi := -float32(last-curIdx)*step, float32(curIdx)*step
			dragOffset.Set(max(lo, min(hi, pos-startPos)))
		case ui.PointerRelease, ui.PointerCancel:
			if !dragging.Peek() {
				return
			}
			if c.Now().Sub(lastTime) > 80*time.Millisecond {
				velocity = 0
			}
			projected := dragOffset.Peek() + velocity*0.12
			next := clampedPeek() - int(math.Round(float64(projected/step)))
			p.Index.Set(max(0, min(last, next)))
			dragging.Set(false)
			dragOffset.Set(0)
		}
	})

	e.Children(func() {
		trackAttrs := []style.Attr{style.Gap(0), style.Position(style.Absolute)}
		if p.Vertical {
			trackAttrs = append(trackAttrs, style.Left(0), style.Top(offsetFn))
		} else {
			trackAttrs = append(trackAttrs, style.Left(offsetFn), style.Top(0))
		}
		track := build().Style(trackAttrs...)
		track.Children(func() {
			for _, slide := range slides {
				var cellAttrs []style.Attr
				if p.Vertical {
					cellAttrs = []style.Attr{style.NoShrink(true), style.Width(w), style.Height(step)}
				} else {
					cellAttrs = []style.Attr{style.NoShrink(true), style.Width(step), style.Height(h)}
				}
				ui.Column().Style(cellAttrs...).Children(slide)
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
	icon, label := arrowLeft, "Previous slide"
	if forward {
		icon, label = arrowRight, "Next slide"
	}
	if p.Vertical {
		if forward {
			icon = arrowDown
		} else {
			icon = arrowUp
		}
	}
	e := btn.Button("", btn.ButtonProps{
		Variant: btn.Outline, Size: btn.SizeIcon,
		Icon: icon, Title: label,
	}).Style(style.Radius(999))
	if p.Index == nil || n <= 1 {
		e.Disabled(true)
	} else if !p.Loop {
		ui.Effect(func() {
			cur := p.Index.Get()
			if forward {
				e.Disabled(cur >= n-1)
			} else {
				e.Disabled(cur <= 0)
			}
		})
	}
	e.OnClick(func() {
		if p.Index == nil || n <= 1 {
			return
		}
		cur := p.Index.Peek()
		if forward {
			if cur < n-1 {
				p.Index.Set(cur + 1)
			} else if p.Loop {
				p.Index.Set(0)
			}
		} else {
			if cur > 0 {
				p.Index.Set(cur - 1)
			} else if p.Loop {
				p.Index.Set(n - 1)
			}
		}
	})
	return e
}
