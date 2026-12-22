// Package modal is the overlay the shadcn modals share: a panel over a frosted,
// dimmed backdrop, fading in and out, which stays built for the way out once the
// caller's flag clears. It is the Dialog, the Alert Dialog and the Sheet's
// backdrop and lifecycle.
package modal

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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

// Options tunes how a modal dismisses.
type Options struct {
	// KeepOnOutside keeps the modal open on a press outside the panel, as
	// shadcn's AlertDialog; Escape still closes it.
	KeepOnOutside bool
}

// Show shows a modal while open is true: a centered panel over a frosted dim,
// which a press outside the panel or Escape closes, by clearing open. draw
// styles the panel, builds its content and moves it: away() is 1 as the panel
// appears, 0 at rest, and 1 again as it goes, for a slide or a scale. The fade
// takes d, or Duration when d is 0.
func Show(open *ui.Signal[bool], d time.Duration, draw func(panel ui.Element, away func() float32)) {
	ShowWith(open, d, draw, Options{})
}

// ShowWith is Show with Options, e.g. an alert dialog that only its buttons close.
func ShowWith(open *ui.Signal[bool], d time.Duration, draw func(panel ui.Element, away func() float32), o Options) {
	if d <= 0 {
		d = Duration
	}
	shown := ui.NewSignal(open.Peek())
	exiting := ui.NewSignal(false)
	anim := ui.Animation{Duration: d, Ease: ease}
	dim := ui.NewAnimated(0, ui.Animation{Duration: d, Ease: ease, NonMotion: true})
	away := ui.NewAnimated(1, anim)
	var cancelExit func()
	c := ui.Current()
	dir := ui.Untrack(c.Direction)
	stopExit := func() {
		if cancelExit != nil {
			cancelExit()
			cancelExit = nil
		}
	}
	ui.OnCleanup(stopExit)
	if open.Peek() {
		dim.Set(1)
		away.Set(0)
	}
	ui.Watch(open.Get, func(isOpen, _ bool) {
		if isOpen {
			stopExit()
			exiting.Set(false)
			shown.Set(true)
			dim.Set(1)
			away.Set(0)
		} else if shown.Peek() {
			stopExit()
			exiting.Set(true)
			dim.Set(0)
			away.Set(1)
			cancelExit = c.After(d, func() {
				cancelExit = nil
				if !open.Peek() {
					exiting.Set(false)
					shown.Set(false)
				}
			})
		}
	})

	ui.Show(shown, func() {
		ui.Overlay(func() {
			back := ui.Box().Direction(dir).Style(
				style.Position(style.Absolute),
				style.Left(0), style.Top(0), style.Right(0), style.Bottom(0),
				style.Align(style.Center), style.Justify(style.Center),
			).Modal()
			if !o.KeepOnOutside {
				back.OnClick(func() {
					open.Set(false)
				})
			}
			back.OverlayShortcut(0, ui.KeyEscape, func() {
				open.Set(false)
			})
			ui.Effect(func() {
				_ = dim.Get()
				back.Repaint()
			})
			back.Draw(func(pt *ui.Painter, r ui.Rect) {
				v := dim.Peek()
				frost.Paint(pt, r, BlurSigma*v, DimAlpha*v)
			})
			back.Children(func() {
				panel := ui.Box().Role(ui.RoleDialog)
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
	panel.Style(ui.LivePose(func() style.Transform {
		sc := 1 - 0.05*away()
		return style.Transform{ScaleX: sc, ScaleY: sc}
	}))
}
