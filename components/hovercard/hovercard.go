// Package hovercard is the shadcn/ui Hover Card for MyGo: a rich preview
// panel that shows while the pointer rests on its trigger, and goes a moment
// after it leaves the trigger and the panel.
package hovercard

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/direction"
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

const defaultCloseDelay = 300 * time.Millisecond

var fade = &ui.Transition{
	Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut},
	Opacity:   true,
}

// Card shows a panel over trigger while open is true. It opens the card as
// the pointer comes over the trigger, and closes it once the pointer has left
// both the trigger and the panel for Props.CloseDelay: a card that goes on
// hover alone, with no press needed.
func Card(trigger ui.Element, open *ui.Signal[bool], p Props, content func()) ui.Element {
	tk := theme.TokensOf()
	rtl := direction.RTL()
	w := p.Width
	if w == 0 {
		w = 256
	}
	side := p.Side
	if side == SideInlineStart || side == SideInlineEnd {
		if rtl {
			if side == SideInlineStart {
				side = SideRight
			} else {
				side = SideLeft
			}
		} else {
			if side == SideInlineStart {
				side = SideLeft
			} else {
				side = SideRight
			}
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
	align := s.Center
	switch p.Align {
	case AlignStart:
		align = s.Start
	case AlignEnd:
		align = s.End
	}
	delay := p.Delay
	if delay <= 0 {
		// Negative opens at once; zero in Props means immediate, as before.
		delay = -1
	}
	closeDelay := p.CloseDelay
	if closeDelay == 0 {
		closeDelay = defaultCloseDelay
	}
	opts := ui.PreviewCardOptions{
		Placement:  ui.Placement{Side: uiSide, Align: align, Offset: 4},
		Delay:      delay,
		CloseDelay: closeDelay,
		Open:       open,
	}
	ui.PreviewCardBase(trigger, func(pan ui.Element) {
		// The base hides hover-only panels from assistive technology; a hover
		// card is readable content, named as a popup.
		if rtl {
			pan.Direction(ui.RightToLeft)
		}
		pan.AccessHidden(false)
		pan.Role(ui.RolePopup)
		pan.Style(
			ui.Animate(fade), s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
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
		)
		pan.Children(content)
	}, opts)
	return trigger
}
