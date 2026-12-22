// Package shimmer is shadcn's shimmer utility for MyGo: a highlight band
// sweeping across text for streaming or in-progress content.
package shimmer

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

var frames = []ui.Keyframe{
	{At: 0, Value: 0},
	{At: 2 * time.Second, Value: 1, Ease: ui.Linear},
}

var options = ui.KeyframeOptions{Repeat: ui.RepeatForever}

// Text sweeps a highlight band across the text, as shadcn's shimmer.
// Light: the highlight is currentColor at alpha×0.2 — the text FADES where
// the band passes — so the base is the faded copy and the full color rides
// an inverted mask (a layer can only add ink, not take it away). Dark: the
// highlight brightens, so the base is muted and the bright copy rides the
// band itself. Build the text twice through title, same size and font.
func Text(tk *theme.Tokens, title func() ui.Element) ui.Element {
	wrap := ui.Box().Style(s.NoShrink(true))
	wrap.Children(func() {
		var hi ui.Element
		if tk.Dark {
			title().Style(s.TextColor(tk.MutedForeground))
			hi = title().Style(s.TextColor(tk.Foreground), s.Position(s.Absolute), s.Left(0), s.Top(0))
		} else {
			title().Style(s.TextColor(tk.Foreground.Alpha(0.2)))
			hi = title().Style(s.TextColor(tk.Foreground), s.Position(s.Absolute), s.Left(0), s.Top(0))
		}
		anim := ui.Keyframes(frames, options)
		clamp := func(v float32) float32 { return max(0, min(1, v)) }
		black := s.RGB(0, 0, 0)
		half := s.RGBA(0, 0, 0, 0.5)
		// The band follows the keyframed value: each step moves the mask.
		ui.Effect(func() {
			t := anim.Get()
			// The band is ~90 DIP wide (3ch + 40px), crossing in 2 s. It leans
			// 20° like shadcn's shimmer: calc(90deg + var(--shimmer-angle)),
			// whose --shimmer-angle defaults to 20deg.
			center := -0.3 + 1.6*t
			if tk.Dark {
				hi.Mask(ui.Mask{Image: ui.LinearGradient{Angle: 110, Stops: []ui.GradientStop{
					{Color: s.Transparent, At: clamp(center - 0.3)},
					{Color: half, At: clamp(center - 0.15)},
					{Color: black, At: clamp(center)},
					{Color: half, At: clamp(center + 0.15)},
					{Color: s.Transparent, At: clamp(center + 0.3)},
				}}})
			} else {
				hi.Mask(ui.Mask{Image: ui.LinearGradient{Angle: 110, Stops: []ui.GradientStop{
					{Color: black, At: 0},
					{Color: black, At: clamp(center - 0.3)},
					{Color: half, At: clamp(center - 0.15)},
					{Color: s.Transparent, At: clamp(center)},
					{Color: half, At: clamp(center + 0.15)},
					{Color: black, At: clamp(center + 0.3)},
					{Color: black, At: 1},
				}}})
			}
		})
	})
	return wrap
}
