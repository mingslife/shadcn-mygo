// Package carousel is the shadcn/ui Carousel for MyGo: a clipped viewport
// whose slides glide sideways, with round arrow buttons stepping through
// them.
package carousel

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Props configures the viewport and its arrows.
type Props struct {
	// Index is the slide shown; the arrows keep it in range.
	Index *int
	// Width and Height size the viewport; 0 uses 320×180.
	Width, Height float32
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

// Carousel draws the viewport of slides, gliding 300 ms between them.
func Carousel(c *ui.Context, p Props, slides []func()) ui.Element {
	w, h := p.size()
	if *p.Index < 0 {
		*p.Index = 0
	}
	if *p.Index > len(slides)-1 {
		*p.Index = len(slides) - 1
	}
	e := ui.Box(c).Width(w).Height(h).Radius(theme.TokensOf(c).Radius + 2).
		Clip().Shrink(0)
	offset := e.AnimateTo("slide", -float32(*p.Index)*w, ui.Animation{
		Duration: 300 * time.Millisecond,
	})
	e.Children(func() {
		track := ui.Row(c).Gap(0).Absolute().Left(offset).Top(0)
		track.Children(func() {
			for _, s := range slides {
				ui.Column(c).Width(w).Height(h).Shrink(0).Children(s)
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
	atEdge := *p.Index <= 0
	label, icon := "Previous slide", chevronLeft
	if forward {
		atEdge = *p.Index >= n-1
		label, icon = "Next slide", chevronRight
	}
	e := ui.ButtonBase(c).Size(32, 32).Center().Radius(999).
		Border(1, tk.Input).Background(tk.Background).
		Cursor(ui.CursorPointer).FocusRing(false).Shrink(0).Label(label)
	if e.Hovered() && !atEdge {
		e.Background(tk.Muted)
	}
	if atEdge {
		e.Disabled(true).Opacity(0.5)
	}
	e.Children(func() {
		ui.Icon(c, icon).FontSize(16).TextColor(tk.Foreground)
	})
	if e.Clicked() && !atEdge {
		if forward {
			*p.Index++
		} else {
			*p.Index--
		}
		return e, true
	}
	return e, false
}

var (
	chevronLeft  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m15 18-6-6 6-6"/></svg>`))
	chevronRight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
)
