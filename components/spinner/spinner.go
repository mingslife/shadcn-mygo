// Package spinner is the shadcn/ui Spinner for MyGo: a rotating arc showing
// a loading state, sized by FontSize on the returned element (16 default).
package spinner

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// spin matches CSS animate-spin: a linear full turn per second, forever.
var spinFrames = []ui.Keyframe{
	{At: 0, Value: 0},
	{At: time.Second, Value: 360, Ease: ui.Linear},
}

var spinOptions = ui.KeyframeOptions{Repeat: ui.RepeatForever}

var arc = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M21 12a9 9 0 1 1-6.219-8.56"/></svg>`))

// Spinner draws the rotating arc in the muted color, as an svg inheriting
// its context's text color; set TextColor to override it.
func Spinner() ui.Element {
	spin := ui.Keyframes(spinFrames, spinOptions)
	return ui.Icon(arc).Style(
		s.FontSize(16),
		s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
		s.Rotate(spin.Get),
	)
}
