// Package carousel is the shadcn/ui Carousel for MyGo: a clipped viewport
// whose slides glide between positions, with round arrow buttons stepping
// through them.
package carousel

import (
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/direction"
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
	// Gap is the spacing each slide reserves on its trailing side, as the
	// docs' CarouselContent -ml-4 / CarouselItem pl-4 pair; 0 uses 16.
	// The step is (Width or Height + Gap) / Visible.
	Gap float32
	// Vertical glides the slides top to bottom, as orientation="vertical".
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

func (p Props) gap() float32 {
	if p.Gap <= 0 {
		return 16
	}
	return p.Gap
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
	// In RTL the row lays its first slide at the right, and the track moves
	// right (+) to bring later slides in from the left.
	rtl := !p.Vertical && direction.RTL()
	sign := float32(-1)
	if rtl {
		sign = 1
	}
	e := ui.Box().Style(style.Width(w), style.Height(h), style.Position(style.Relative), style.Overflow(style.Clip), style.NoShrink(true))
	gap := p.gap()
	step := (w + gap) / float32(p.visible())
	if p.Vertical {
		step = (h + gap) / float32(p.visible())
	}
	snap := ui.Animation{Duration: 300 * time.Millisecond, Ease: ui.EaseOut}
	posOf := func(i int) float32 { return sign * float32(i) * step }
	slide := ui.AnimateTo(func() float32 {
		return posOf(cur.Get())
	}, snap)

	dragging := ui.NewSignal(false)
	var start, base, lastPos float32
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
			start, base, lastPos, lastT, velocity = pos, slide.Peek(), pos, ev.Time, 0
		case ui.PointerMove:
			if !dragging.Peek() || ev.Button != 0 {
				return
			}
			if dt := ev.Time - lastT; dt > 0 {
				velocity = (pos - lastPos) / float32(dt) * 1000
			}
			lastPos, lastT = pos, ev.Time
			// The track follows the pointer and cannot be pulled past its ends.
			off := base + (pos - start)
			if rtl {
				off = max(0, min(float32(last)*step, off))
			} else {
				off = max(-float32(last)*step, min(0, off))
			}
			slide.Jump(off)
		case ui.PointerRelease, ui.PointerCancel:
			if !dragging.Peek() {
				return
			}
			dragging.Set(false)
			target := posOf(cur.Peek())
			if ev.Kind == ui.PointerRelease {
				// A flick (over ~300 DIP/s) carries the snap one position further.
				projected := slide.Peek() + velocity*0.12
				i := max(0, min(last, int(math.Round(float64(projected/(sign*step))))))
				target = posOf(i)
				p.Index.Set(i)
			}
			// Snap from where the finger let go, not from the old slide.
			slide.Animate(target, snap)
		}
	})

	build := ui.Row
	if p.Vertical {
		build = ui.Column
	}
	e.Children(func() {
		track := build().Style(style.Position(style.Absolute), style.Gap(0))
		if p.Vertical {
			track.Style(style.Left(0), style.Top(func() float32 { return slide.Get() }))
		} else if rtl {
			// Anchored at the right edge; sliding right by -slide brings the
			// next (left) slide into view.
			track.Style(style.Top(0), style.Right(func() float32 { return -slide.Get() }))
		} else {
			track.Style(style.Top(0), style.Left(func() float32 { return slide.Get() }))
		}
		track.Children(func() {
			for _, slideFn := range slides {
				cell := ui.Column().Style(style.NoShrink(true))
				if p.Vertical {
					// The trailing gap is padding-bottom, as the item's pt/pl.
					cell.Style(style.Width(w), style.Height(step), style.PaddingBottom(gap))
				} else {
					cell.Style(style.Width(step), style.Height(h), style.PaddingEnd(gap))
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
	} else if direction.RTL() {
		// Mirrored, as cn-rtl-flip: back points right and next points left.
		icon = chevronRight
		if forward {
			icon = chevronLeft
		}
	}
	// The docs' outline icon-sm button (28 square, rounded-full): border-input,
	// background (input/30 in dark), muted hover, disabled at half opacity.
	e := ui.ButtonBase().Style(
		style.Width(28), style.Height(28), style.Align(style.Center), style.Justify(style.Center),
		style.Radius(999), style.BorderWidth(1),
		style.BorderColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Input })),
		style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color {
			if t.Dark {
				return theme.Over(t.Background, t.Input.Alpha(0.3))
			}
			return t.Background
		})),
		style.Cursor(style.CursorPointer), style.NoShrink(true),
		style.Hover(style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color {
			if t.Dark {
				return theme.Over(t.Background, t.Input.Alpha(0.5))
			}
			return t.Muted
		}))),
		style.FocusVisible(
			style.BorderColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Ring })),
			style.Shadow(style.BoxShadow{Spread: 3, Color: theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Ring.Alpha(0.5) })}),
		),
		style.Opacity(func() float64 {
			if atEdge.Get() {
				return 0.5
			}
			return 1
		}),
	).FocusRing(false).Label(label)
	e.Disabled(atEdge).DimDisabled(false)
	e.Children(func() {
		ui.Icon(icon).Style(style.FontSize(14), style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })))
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
