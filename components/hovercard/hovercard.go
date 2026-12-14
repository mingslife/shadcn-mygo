// Package hovercard is the shadcn/ui Hover Card for MyGo: a rich preview
// panel that shows while the pointer rests on its trigger, and goes a moment
// after it leaves the trigger and the panel.
package hovercard

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Props configures the panel.
type Props struct {
	// Width sets the panel width; 0 uses 256 (shadcn's w-64).
	Width float32
	// CloseDelay is how long the card waits after the pointer leaves it before
	// going, so that crossing the gap between the trigger and the card keeps
	// it; 0 uses 300 ms, as shadcn's hover card does.
	CloseDelay time.Duration
}

// shadcn's hover card fades in and out over 100 ms, a step small and clear.
var fade = ui.ElementTransition{
	Duration:     100 * time.Millisecond,
	Ease:         ui.CubicBezier(0.4, 0, 0.2, 1),
	Enter:        &ui.Motion{Y: -8, Opacity: 0, Scale: 0.95, Flip: true},
	Exit:         &ui.Motion{Y: -8, Opacity: 0, Scale: 0.95, Flip: true},
	ExitDuration: 100 * time.Millisecond,
}

const defaultCloseDelay = 300 * time.Millisecond

// life is when the pointer left a card, which its close delay counts from,
// and when the card closed, while its fade-out still plays.
type life struct {
	left time.Time
	gone time.Time
}

var lives = map[*bool]*life{}

// Card shows a panel over trigger while *open. It opens the card as the
// pointer comes over the trigger, and closes it once the pointer has left both
// the trigger and the panel for Props.CloseDelay: a card that goes on hover
// alone, with no press needed.
func Card(c *ui.Context, trigger ui.Element, open *bool, p Props, content func()) ui.Element {
	tk := theme.TokensOf(c)
	w := p.Width
	if w == 0 {
		w = 256
	}
	l := lives[open]
	if l == nil {
		l = &life{}
		lives[open] = l
	}

	var panel ui.Element
	el := ui.PopoverBase(c, trigger, open, func(pan ui.Element) {
		pan.Width(w).Gap(10).Padding(10).Radius(tk.Radius).
			Background(tk.Background).TextColor(tk.Foreground).FontSize(14).
			Border(1, tk.Foreground.Alpha(0.1)).
			Shadow(0, 10, 15, -3, ui.RGBA(0, 0, 0, 0.1)).
			Shadow(0, 4, 6, -4, ui.RGBA(0, 0, 0, 0.1)).
			Transition(fade)
		pan.Children(content)
		panel = pan
	})

	// The pointer on the trigger or the panel keeps the card; off both, the
	// close delay counts, so that crossing the gap between them does not close
	// it. Hovered reports the pointer over the element or what it holds.
	now := c.Now()
	switch {
	case trigger.Hovered() || panel.Hovered():
		l.left, l.gone = time.Time{}, time.Time{}
		if !*open {
			*open = true
			// The panel builds on the next frame: ask for it, as this one
			// finished with the card still shut.
			c.Invalidate()
		}
	case *open:
		if l.left.IsZero() {
			l.left = now
		}
		wait := p.CloseDelay
		if wait == 0 {
			wait = defaultCloseDelay
		}
		if left := wait - now.Sub(l.left); left > 0 {
			// The card stays for the rest of the delay: ask for the frame that
			// closes it when the delay is up.
			c.After(left)
		} else {
			*open, l.left, l.gone = false, time.Time{}, now
			// The copy that fades out paints while frames come, and this is the
			// frame it appears in: ask for the next.
			c.AnimationFrame()
		}
	case !l.gone.IsZero():
		// The card is a copy on its way out, which paints while frames come.
		if now.Before(l.gone.Add(fade.ExitDuration)) {
			c.AnimationFrame()
		} else {
			l.gone = time.Time{}
			delete(lives, open)
		}
	}
	return el
}
