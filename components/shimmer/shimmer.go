// Package shimmer is the shadcn/ui shimmer utility for MyGo: an animated
// sweeping highlight over text during streaming or loading states.
package shimmer

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Props struct {
	// Duration is one sweep cycle; defaults to 1.6s.
	Duration time.Duration
	// FontSize overrides text size; defaults to 14.
	FontSize float32
}

// Shimmer renders text with an animated highlight sweep.
func Shimmer(text string, p Props) ui.Element {
	dur := p.Duration
	if dur <= 0 {
		dur = 1600 * time.Millisecond
	}
	fs := p.FontSize
	if fs <= 0 {
		fs = 14
	}
	phase := ui.Keyframes([]ui.Keyframe{
		{At: 0, Value: 0},
		{At: dur, Value: 1, Ease: ui.Linear},
	}, ui.KeyframeOptions{Repeat: ui.RepeatForever})

	box := ui.Box().Style(s.Overflow(s.Clip))
	box.Children(func() {
		ui.Text(text).Style(
			s.FontSize(fs), s.SingleLine(true),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
		)
		overlay := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0))
		overlay.Draw(func(pt *ui.Painter, r ui.Rect) {
			if r.W <= 0 {
				return
			}
			t := phase.Peek()
			bandW := max(24, r.W*0.3)
			x := r.X - bandW + t*(r.W+bandW)
			tk := theme.TokensOf()
			pt.Fill(ui.Rect{X: x, Y: r.Y, W: bandW, H: r.H}, tk.Background.Alpha(0.45), 4)
		})
		ui.Effect(func() {
			_ = phase.Get()
			overlay.Repaint()
		})
	})
	return box
}
