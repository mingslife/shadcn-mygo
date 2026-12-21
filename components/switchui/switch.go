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

var transition = &ui.Transition{
	Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)},
	Colors:    true,
}

var thumbMotion = ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)}

// Switch draws a track toggling on with a sliding thumb.
func Switch(on *ui.Signal[bool], p Props) ui.Element {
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
		s.BorderWidth(1),
		s.BorderColor(s.Transparent),
		s.Background(func() s.Color {
			t := theme.TokensOf()
			if on.Get() {
				return t.Primary
			}
			if t.Dark {
				return theme.Over(t.Background, t.Input.Alpha(0.8))
			}
			return t.Input
		}),
		ui.Animate(transition),
	}
	if p.Disabled {
		attrs = append(attrs, s.Opacity(0.5))
	} else {
		attrs = append(attrs, s.FocusVisible(
			s.BorderWidth(1),
			s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring })),
			s.Shadow(s.BoxShadow{Spread: 3, Color: theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring.Alpha(0.5) })}),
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
		if on.Get() {
			return w - thumb - 2.4
		}
		return 0
	}, thumbMotion)

	track.Children(func() {
		ui.Box().Style(
			s.Width(thumb),
			s.Height(thumb),
			s.Radius(thumb/2),
			s.Background(func() s.Color {
				t := theme.TokensOf()
				if t.Dark {
					if on.Get() {
						return t.PrimaryForeground
					}
					return t.Foreground
				}
				return t.Background
			}),
			ui.LivePose(func() s.Transform { return s.Transform{X: x.Get()} }),
		)
	})
	return track
}
