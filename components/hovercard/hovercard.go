// Package hovercard is the shadcn/ui Hover Card for MyGo: a rich preview
// panel that shows while the pointer rests on its trigger, and goes a moment
// after it leaves the trigger and the panel.
package hovercard

import (
	"time"

	s "github.com/egoist/mygo/style"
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

var fade = &ui.Transition{
	Animation:    ui.Animation{Duration: 100 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)},
	ExitDuration: 100 * time.Millisecond,
	Opacity:      true,
	Pose:         true,
	Flip:         true,
}

const defaultCloseDelay = 300 * time.Millisecond

// Card shows a panel over trigger while open is true. It opens the card as the
// pointer comes over the trigger, and closes it once the pointer has left both
// the trigger and the panel for Props.CloseDelay.
func Card(trigger ui.Element, open *ui.Signal[bool], p Props, content func()) {
	c := ui.Current()
	tk := theme.TokensOf()
	w := p.Width
	if w == 0 {
		w = 256
	}
	wait := p.CloseDelay
	if wait == 0 {
		wait = defaultCloseDelay
	}

	var overTrigger, overPanel bool
	var cancel func()
	stopTimer := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	sync := func() {
		if overTrigger || overPanel {
			stopTimer()
			open.Set(true)
			return
		}
		if open.Peek() && cancel == nil {
			cancel = c.After(wait, func() {
				cancel = nil
				if !overTrigger && !overPanel {
					open.Set(false)
				}
			})
		}
	}
	ui.OnCleanup(stopTimer)

	trigger.OnHover(func(in bool) {
		overTrigger = in
		sync()
	})

	ui.PopoverBase(trigger, open, func(pan ui.Element) {
		pan.Style(
			s.Width(w),
			s.Gap(10),
			s.Padding(10),
			s.Radius(tk.Radius),
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Background })),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
			s.FontSize(14),
			s.BorderWidth(1),
			s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground.Alpha(0.1) })),
			s.Shadow(
				s.BoxShadow{Y: 10, Blur: 15, Spread: -3, Color: s.RGBA(0, 0, 0, 0.1)},
				s.BoxShadow{Y: 4, Blur: 6, Spread: -4, Color: s.RGBA(0, 0, 0, 0.1)},
			),
			s.Enter(s.Y(-8), s.Opacity(0), s.Scale(0.95)),
			s.Exit(s.Y(-8), s.Opacity(0), s.Scale(0.95)),
			ui.Animate(fade),
		)
		pan.OnHover(func(in bool) {
			overPanel = in
			sync()
		})
		pan.Children(content)
	})
}
