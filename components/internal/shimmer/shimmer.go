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
//
// The appearance is chosen at paint time, as theme.TokensOf().Dark is always
// false: its colors are adaptive pairs, not the current appearance.
func Text(tk *theme.Tokens, title func() ui.Element) ui.Element {
	wrap := ui.Box().Style(s.NoShrink(true))
	wrap.Children(func() {
		base := theme.Adaptive(func(t *theme.Tokens) s.Color {
			if t.Dark {
				return t.MutedForeground
			}
			return t.Foreground.Alpha(0.2)
		})
		title().Style(s.TextColor(base))
		hi := title().Style(s.TextColor(tk.Foreground), s.Position(s.Absolute), s.Left(0), s.Top(0))
		anim := ui.Keyframes(frames, options)
		clamp := func(v float32) float32 { return max(0, min(1, v)) }
		black := s.RGB(0, 0, 0)
		half := s.RGBA(0, 0, 0, 0.5)
		// The band follows the keyframed value: each step moves the mask.
		// Each stop pairs the light and the dark color, so the mask itself
		// follows a change of appearance at paint time: light keeps the text
		// outside the band and clears it inside; dark does the reverse.
		ui.Effect(func() {
			t := anim.Get()
			// The band is ~90 DIP wide (3ch + 40px), crossing in 2 s. It leans
			// 20° like shadcn's shimmer: calc(90deg + var(--shimmer-angle)),
			// whose --shimmer-angle defaults to 20deg.
			center := -0.3 + 1.6*t
			hi.Mask(ui.Mask{Image: ui.LinearGradient{Angle: 110, Stops: []ui.GradientStop{
				{Color: s.LightDark(black, s.Transparent), At: 0},
				{Color: s.LightDark(black, s.Transparent), At: clamp(center - 0.3)},
				{Color: s.LightDark(half, half), At: clamp(center - 0.15)},
				{Color: s.LightDark(s.Transparent, black), At: clamp(center)},
				{Color: s.LightDark(half, half), At: clamp(center + 0.15)},
				{Color: s.LightDark(black, s.Transparent), At: clamp(center + 0.3)},
				{Color: s.LightDark(black, s.Transparent), At: 1},
			}}})
		})
	})
	return wrap
}
