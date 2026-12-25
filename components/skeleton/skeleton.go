// Package skeleton is the shadcn/ui Skeleton for MyGo: a muted rounded
// placeholder pulsing while content loads. Size it with Width/Height on the
// returned element.
package skeleton

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// pulse matches CSS animate-pulse: opacity 1 → 0.5 → 1 over 2s, easing
// cubic-bezier(0.4, 0, 0.6, 1) on each half, repeating forever.
var pulseFrames = []ui.Keyframe{
	{At: 0, Value: 1},
	{At: time.Second, Value: 0.5, Ease: ui.CubicBezier(0.4, 0, 0.6, 1)},
	{At: 2 * time.Second, Value: 1, Ease: ui.CubicBezier(0.4, 0, 0.6, 1)},
}

var pulseOptions = ui.KeyframeOptions{Repeat: ui.RepeatForever, NonMotion: true}

// Skeleton draws a placeholder box whose opacity pulses in a loop.
func Skeleton() ui.Element {
	tk := theme.TokensOf()
	e := ui.Box().Style(s.Radius(tk.Radius-2), s.Background(tk.Muted), s.NoShrink(true))
	e.Style(ui.LiveOpacity(ui.Keyframes(pulseFrames, pulseOptions)))
	return e
}
