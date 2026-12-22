// Package modal is the overlay the shadcn modals share: a panel over a frosted,
// dimmed backdrop, fading in and out, which stays built for the way out once the
// caller's flag clears. It is the Dialog, the Alert Dialog and the Sheet's
// backdrop and lifecycle.
package modal

import (
	"time"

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

// fade returns the timelines a modal of duration d plays: the dim appearing
// and going, and the panel's own fade the other way, from 1 to 0 as it appears
// and back as it goes.
func fade(d time.Duration) (dimIn, dimOut, fadeIn, fadeOut []ui.Keyframe) {
	dimIn = []ui.Keyframe{{At: 0, Value: 0}, {At: d, Value: 1, Ease: ease}}
	dimOut = []ui.Keyframe{{At: 0, Value: 1}, {At: d, Value: 0, Ease: ease}}
	fadeIn = []ui.Keyframe{{At: 0, Value: 1}, {At: d, Value: 0, Ease: ease}}
	fadeOut = []ui.Keyframe{{At: 0, Value: 0}, {At: d, Value: 1, Ease: ease}}
	return dimIn, dimOut, fadeIn, fadeOut
}

// The keys tell the timelines apart, so that going out replays rather than
// holding where coming in came to: empty structs would all compare equal.
type animKey int

const (
	dimInKey animKey = iota
	dimOutKey
	fadeInKey
	fadeOutKey
)

// phase is a modal's life beyond the caller's flag: it stays built to fade out,
// and the press that opens it must not count as a dismissal.
type phase struct {
	shown, closing, opening bool
}

var lives = map[*bool]*phase{}

// Options tunes how a modal dismisses.
type Options struct {
	// KeepOnOutside keeps the modal open on a press outside the panel, as
	// shadcn's AlertDialog; Escape still closes it.
	KeepOnOutside bool
}

// Show shows a modal while *open: a centered panel over a frosted dim, which a
// press outside the panel or Escape closes, by clearing *open. draw styles the
// panel, builds its content and moves it: away is 1 as the panel appears, 0 at
// rest, and 1 again as it goes, for a slide or a scale. The fade takes d, or
// Duration when d is 0.
//
// DialogBase drops its panel on the frame the flag clears, so a modal that
// fades out carries its own overlay, and drives both with Keyframes — which
// plays in a parent built this frame, where a Transition's Enter does not.
func Show(c *ui.Context, open *bool, d time.Duration, draw func(panel ui.Element, away float32)) ui.Element {
	return ShowWith(c, open, d, draw, Options{})
}

// ShowWith is Show with Options, e.g. an alert dialog that only its buttons close.
func ShowWith(c *ui.Context, open *bool, d time.Duration, draw func(panel ui.Element, away float32), o Options) ui.Element {
	if d <= 0 {
		d = Duration
	}
	dimIn, dimOut, fadeIn, fadeOut := fade(d)
	l := lives[open]
	if l == nil {
		l = &phase{}
		lives[open] = l
	}
	switch {
	case *open:
		if !l.shown {
			l.shown, l.opening = true, true
		}
		l.closing = false
	case !l.shown:
		delete(lives, open)
		return ui.Element{}
	case !l.closing:
		l.closing = true
	}

	var panel ui.Element
	ui.Overlay(c, func() {
		back := ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).Center().Modal()
		// The press that opens the modal landed outside the panel, so it is no
		// dismissal on that frame.
		if !o.KeepOnOutside && back.Clicked() && !l.opening || back.OverlayShortcut(0, ui.KeyEscape) {
			*open, l.closing = false, true
		}
		l.opening = false

		dk, df := dimInKey, dimIn
		if l.closing {
			dk, df = dimOutKey, dimOut
		}
		dim := back.Keyframes(dk, df, ui.KeyframeOptions{NonMotion: true})
		back.Draw(func(pt *ui.Painter, r ui.Rect) {
			frost.Paint(pt, r, BlurSigma*dim, DimAlpha*dim)
		})

		back.Children(func() {
			panel = ui.Box(c).Role(ui.RoleDialog)
			// A press on empty panel space must not hit the backdrop behind it.
			panel.Clicked()
			fk, ff := fadeInKey, fadeIn
			if l.closing {
				fk, ff = fadeOutKey, fadeOut
			}
			away := panel.Keyframes(fk, ff, ui.KeyframeOptions{})
			draw(panel, away)
			if l.closing && away >= 0.99 {
				l.shown, l.closing = false, false
				delete(lives, open)
			}
		})
	})
	return panel
}

// SetOpacity makes the panel clear as it appears and as it goes, opaque at rest.
func SetOpacity(panel ui.Element, away float32) { panel.Opacity(1 - away) }

// SetZoom scales the panel from 95% as it appears, as shadcn's zoom-in-95.
func SetZoom(panel ui.Element, away float32) {
	s := 1 - 0.05*away
	panel.Scale(s, s)
}
