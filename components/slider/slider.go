// Package slider is the shadcn/ui Slider for MyGo: a draggable thumb on a
// track, bound to the caller's float64 signal between lo and hi.
package slider

import (
	s "github.com/egoist/mygo/style"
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

// Slider draws the track and thumb for value in [lo, hi]. Width comes from
// the caller.
func Slider(value *ui.Signal[float64], lo, hi float64, p Props) ui.Element {
	attrs := []s.Attr{s.Height(20), s.Padding(0, thumb/2, 0, thumb/2), s.Cursor(s.CursorPointer)}
	if p.Disabled {
		attrs = append(attrs, s.Opacity(0.5))
	}
	e := ui.SliderBase(value, lo, hi).Style(attrs...).FocusRing(false)
	if p.Title != "" {
		e.Label(p.Title)
	}
	if p.Disabled {
		e.Disabled(true)
	}
	hovered := ui.NewSignal(false)
	pressed := ui.NewSignal(false)
	e.OnHover(hovered.Set)
	e.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			pressed.Set(true)
		case ui.PointerRelease, ui.PointerCancel:
			pressed.Set(false)
		}
	})
	ui.Effect(func() {
		_ = value.Get()
		_ = hovered.Get()
		_ = pressed.Get()
		_ = theme.TokensOf()
		e.Repaint()
	})
	e.Draw(func(pt *ui.Painter, r ui.Rect) {
		tk := theme.TokensOf()
		t := float32((value.Peek() - lo) / (hi - lo))
		inner := ui.Rect{X: r.X + thumb/2, Y: r.Y + r.H/2 - 2, W: r.W - thumb, H: 4}
		pt.Fill(inner, tk.Muted, 2)
		if t > 0 {
			filled := inner
			filled.W = inner.W * t
			pt.Fill(filled, tk.Primary, 2)
		}
		x := inner.X + inner.W*t - thumb/2
		box := ui.Rect{X: x, Y: r.Y + r.H/2 - thumb/2, W: thumb, H: thumb}
		if (hovered.Peek() || pressed.Peek()) && !p.Disabled {
			pt.FocusRing(ui.Rect{X: box.X - 1, Y: box.Y - 1, W: box.W + 2, H: box.H + 2}, 999)
		}
		pt.Fill(box, tk.Background, thumb/2)
		pt.Border(box, tk.Primary, 1.5, thumb/2)
	})
	return e
}
