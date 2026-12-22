// Package switchui is the shadcn/ui Switch for MyGo: a sliding thumb on a
// track bound to the caller's bool signal. (Named switchui because switch is a Go
// keyword; import it as switchui or alias it.)
package switchui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Size picks the track: Default is 32×18.4 with a 16 thumb, Small 24×14
// with a 12 thumb.
type Size int

const (
	Default Size = iota
	Small
)

type Props struct {
	// Size picks the track and thumb size.
	Size Size
	// Disabled fades the switch to 50% and stops it responding.
	Disabled bool
	// Title names the switch for assistive technology.
	Title string
}

var transition = ui.Transition{
	Animation: ui.Animation{
		Duration: 150 * time.Millisecond,
		Ease:     ui.CubicBezier(0.4, 0, 0.2, 1),
	},
	Colors: true,
}

var thumbMotion = ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)}

// Switch draws a track toggling on with a sliding thumb.
func Switch(on *ui.Signal[bool], p Props) ui.Element {
	c := ui.Current()
	w, h, thumb := float32(32), float32(18.4), float32(16)
	if p.Size == Small {
		w, h, thumb = 24, 14, 12
	}

	attrs := []s.Attr{
		s.Width(w),
		s.Height(h),
		s.Padding(1.2),
		s.Radius(999),
		s.Cursor(s.CursorPointer),
		ui.Animate(&transition),
		s.BorderWidth(1),
		s.BorderColor(s.Transparent),
		s.Background(func() s.Color {
			if on.Get() {
				return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Primary })
			}
			return theme.Adaptive(func(t *theme.Tokens) s.Color {
				if t.Dark {
					return theme.Over(t.Background, t.Input.Alpha(0.8))
				}
				return t.Input
			})
		}),
	}
	if p.Disabled {
		attrs = append(attrs, s.Opacity(0.5))
	} else {
		ring := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring })
		ringHalf := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring.Alpha(0.5) })
		attrs = append(attrs, s.FocusVisible(
			s.BorderColor(ring),
			s.Shadow(s.BoxShadow{Spread: 3, Color: ringHalf}),
		))
	}

	track := ui.SwitchBase(on).Style(attrs...).FocusRing(false)
	if p.Title != "" {
		track.Label(p.Title)
	}
	if p.Disabled {
		track.Disabled(true)
	}

	x := ui.AnimateTo(func() float32 {
		if !on.Get() {
			return 0
		}
		// The border also takes up space alongside the track's padding.
		targetX := w - thumb - 2.4 - 2
		if c.Direction() == ui.RightToLeft {
			targetX = -targetX
		}
		return targetX
	}, thumbMotion)

	track.Children(func() {
		ui.Box().Style(
			s.Width(thumb),
			s.Height(thumb),
			s.Radius(thumb/2),
			s.Background(func() s.Color {
				checked := on.Get()
				return theme.Adaptive(func(t *theme.Tokens) s.Color {
					if t.Dark {
						if checked {
							return t.PrimaryForeground
						}
						return t.Foreground
					}
					return t.Background
				})
			}),
			s.X(x.Get),
		)
	})
	return track
}
