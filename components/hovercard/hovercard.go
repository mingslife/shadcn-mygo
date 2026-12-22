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

// Side is the preferred placement of the card relative to its trigger.
type Side int

const (
	SideBottom Side = iota
	SideTop
	SideLeft
	SideRight
	SideInlineStart
	SideInlineEnd
)

// Align controls the panel's alignment along its trigger.
type Align int

const (
	AlignCenter Align = iota
	AlignStart
	AlignEnd
)

// Props configures the panel.
type Props struct {
	// Width sets the panel width; 0 uses 256 (shadcn's w-64).
	Width float32
	// Side and Align choose a preferred placement; the panel flips to fit.
	Side  Side
	Align Align
	// Delay is the time the pointer must stay on the trigger before opening.
	// Zero opens immediately.
	Delay time.Duration
	// CloseDelay is how long the card waits after the pointer leaves it before
	// going, so that crossing the gap between the trigger and the card keeps
	// it; 0 uses 300 ms, as shadcn's hover card does.
	CloseDelay time.Duration
}

// shadcn's hover card fades in and out over 100 ms, a step small and clear.
var fade = ui.Transition{
	Animation: ui.Animation{
		Duration: 100 * time.Millisecond,
		Ease:     ui.CubicBezier(0.4, 0, 0.2, 1),
	},
	ExitDuration: 100 * time.Millisecond,
	ExitEase:     ui.CubicBezier(0.4, 0, 0.2, 1),
	Opacity:      true,
	Pose:         true,
}

const defaultCloseDelay = 300 * time.Millisecond

// Card shows a panel over trigger while open is true. It opens the card as the
// pointer comes over the trigger, and closes it once the pointer has left both
// the trigger and the panel for Props.CloseDelay: a card that goes on hover
// alone, with no press needed.
func Card(trigger ui.Element, open *ui.Signal[bool], p Props, content func()) ui.Element {
	c := ui.Current()
	tk := theme.TokensOf()
	w := p.Width
	if w == 0 {
		w = 256
	}
	closeDelay := p.CloseDelay
	if closeDelay == 0 {
		closeDelay = defaultCloseDelay
	}

	var trigHovered, panelHovered bool
	var cancelOpen, cancelClose func()
	clearTimers := func() {
		if cancelOpen != nil {
			cancelOpen()
			cancelOpen = nil
		}
		if cancelClose != nil {
			cancelClose()
			cancelClose = nil
		}
	}
	ui.OnCleanup(clearTimers)

	updateHover := func() {
		if trigHovered || panelHovered {
			if cancelClose != nil {
				cancelClose()
				cancelClose = nil
			}
			if !open.Peek() && cancelOpen == nil {
				if p.Delay <= 0 {
					open.Set(true)
				} else {
					cancelOpen = c.After(p.Delay, func() {
						cancelOpen = nil
						if trigHovered || panelHovered {
							open.Set(true)
						}
					})
				}
			}
			return
		}
		if cancelOpen != nil {
			cancelOpen()
			cancelOpen = nil
		}
		if open.Peek() && cancelClose == nil {
			cancelClose = c.After(closeDelay, func() {
				cancelClose = nil
				if !trigHovered && !panelHovered {
					open.Set(false)
				}
			})
		}
	}

	trigger.OnHover(func(in bool) {
		trigHovered = in
		updateHover()
	})

	place := placementOf(p.Side, p.Align, ui.Untrack(c.Direction))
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
			ui.Animate(&fade),
			s.Enter(s.Y(-8), s.Opacity(0), s.Scale(0.95)),
			s.Exit(s.Y(-8), s.Opacity(0), s.Scale(0.95)),
		)
		pan.OnHover(func(in bool) {
			panelHovered = in
			updateHover()
		})
		ui.OnCleanup(func() {
			panelHovered = false
		})
		pan.Children(content)
	}, place)

	return trigger
}

func placementOf(side Side, align Align, direction ui.Direction) ui.Placement {
	if side == SideInlineStart {
		side = SideLeft
		if direction == ui.RightToLeft {
			side = SideRight
		}
	} else if side == SideInlineEnd {
		side = SideRight
		if direction == ui.RightToLeft {
			side = SideLeft
		}
	}
	var uiSide ui.Side
	switch side {
	case SideTop:
		uiSide = ui.SideTop
	case SideLeft:
		uiSide = ui.SideLeft
	case SideRight:
		uiSide = ui.SideRight
	default:
		uiSide = ui.SideBottom
	}
	uiAlign := s.Center
	switch align {
	case AlignStart:
		uiAlign = s.Start
	case AlignEnd:
		uiAlign = s.End
	}
	return ui.Placement{Side: uiSide, Align: uiAlign, Offset: 4}
}
