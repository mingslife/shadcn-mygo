// Package modal is the overlay the shadcn modals share: a panel over a frosted,
// dimmed backdrop, fading in and out, which stays built for the way out once the
// caller's flag clears. It is the Dialog, the Alert Dialog and the Sheet's
// backdrop and lifecycle.
package modal

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/direction"
	"github.com/mingslife/shadcn-mygo/components/internal/frost"
)

const (
	// Duration is how long the panel and the dim take to fade, as the shadcn
	// overlays' 100 ms.
	Duration = 100 * time.Millisecond
	// BlurSigma and DimAlpha are cn-dialog-overlay's backdrop-blur-xs (4px) and
	// bg-black/10.
	BlurSigma = 4
	DimAlpha  = 0.1
)

var ease = ui.CubicBezier(0.4, 0, 0.2, 1)

// Options tunes how a modal dismisses and how its backdrop is painted.
type Options struct {
	// KeepOnOutside keeps the modal open on a press outside the panel, as
	// shadcn's AlertDialog; Escape still closes it.
	KeepOnOutside bool
	// BlurSigma and DimAlpha override the frosted backdrop's blur radius and
	// dim; zero uses the nova defaults (4, 0.1), as the rhea overlays' 0.3
	// dim and blur-sm (8).
	BlurSigma, DimAlpha float32
}

// Show shows a modal while open is true: a centered panel over a frosted dim,
// which a press outside the panel or Escape closes, by clearing open. draw
// styles the panel, builds its content and moves it: away reports 1 as the
// panel appears, 0 at rest, and 1 again as it goes, for a slide or a scale.
// The fade takes d, or Duration when d is 0.
func Show(open *ui.Signal[bool], d time.Duration, draw func(panel ui.Element, away func() float32)) {
	ShowWith(open, d, draw, Options{})
}

// ShowWith is Show with Options, e.g. an alert dialog that only its buttons close.
func ShowWith(open *ui.Signal[bool], d time.Duration, draw func(panel ui.Element, away func() float32), o Options) {
	// The layer builds later, outside the caller's subtree: keep its direction.
	rtl := direction.RTL()
	if d <= 0 {
		d = Duration
	}
	anim := ui.Animation{Duration: d, Ease: ease}
	shown := ui.NewSignal(open.Peek())
	// Start clear and stand the panel off, so opening at mount animates as
	// opening later does.
	dimStart, awayStart := float32(0), float32(1)
	// The dim follows the panel with the same timing, and only fades
	// (NonMotion), so a reduce-motion setting still shows it.
	dim := ui.NewAnimated(dimStart, ui.Animation{Duration: d, Ease: ease, NonMotion: true})
	away := ui.NewAnimated(awayStart, anim)
	c := ui.Current()
	var cancelExit func()
	stopExit := func() {
		if cancelExit != nil {
			cancelExit()
			cancelExit = nil
		}
	}
	ui.OnCleanup(stopExit)
	ui.Watch(open.Get, func(isOpen, _ bool) {
		if isOpen {
			stopExit()
			shown.Set(true)
			dim.Set(1)
			away.Set(0)
			return
		}
		if !shown.Peek() {
			return
		}
		stopExit()
		dim.Set(0)
		away.Set(1)
		// Keep the panel mounted until it has faded out, as the old lifecycle
		// did, unless the flag came back meanwhile.
		cancelExit = c.After(d, func() {
			cancelExit = nil
			if !open.Peek() {
				shown.Set(false)
			}
		})
	})

	blur, dimAlpha := o.BlurSigma, o.DimAlpha
	if blur <= 0 {
		blur = BlurSigma
	}
	if dimAlpha <= 0 {
		dimAlpha = DimAlpha
	}
	ui.Show(shown, func() {
		ui.Overlay(func() {
			back := ui.Box().Style(
				s.Position(s.Absolute),
				s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
				s.Align(s.Center), s.Justify(s.Center),
			).Modal()
			if !o.KeepOnOutside {
				back.OnClick(func() { open.Set(false) })
			}
			back.OverlayShortcut(0, ui.KeyEscape, func() { open.Set(false) })
			ui.Effect(func() {
				_ = dim.Get()
				back.Repaint()
			})
			back.Draw(func(pt *ui.Painter, r ui.Rect) {
				v := dim.Peek()
				frost.Paint(pt, r, blur*v, dimAlpha*v)
			})
			back.Children(func() {
				panel := ui.Box().Role(ui.RoleDialog)
				// A press on empty panel space must not hit the backdrop behind it.
				panel.OnClick(func() {})
				if rtl {
					panel.Direction(ui.RightToLeft)
				}
				draw(panel, away.Get)
			})
		})
	})
}

// SetOpacity makes the panel clear as it appears and as it goes, opaque at rest.
func SetOpacity(panel ui.Element, away func() float32) {
	panel.Style(ui.LiveOpacity(func() float32 { return 1 - away() }))
}

// SetZoom scales the panel from 95% as it appears, as shadcn's zoom-in-95.
func SetZoom(panel ui.Element, away func() float32) {
	panel.Style(ui.LivePose(func() s.Transform {
		return s.Transform{Scale: 1 - 0.05*away()}
	}))
}
