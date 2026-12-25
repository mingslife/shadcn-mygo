// Package switchui is the shadcn/ui Switch for MyGo: a sliding thumb on a
// track bound to the caller's bool signal. (Named switchui because switch is a
// Go keyword; import it as switchui or alias it.)
package switchui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/direction"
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
	// Invalid marks the switch invalid and adds the destructive border and ring.
	Invalid bool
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

	offBg := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if t.Dark {
			return t.Input.Alpha(0.8)
		}
		return t.Input
	})
	onBg := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Primary })

	attrs := []s.Attr{
		s.Width(w),
		s.Height(h),
		s.Align(s.Center),
		s.Radius(999),
		s.Cursor(s.CursorPointer),
		s.BorderWidth(1),
		s.BorderColor(s.Transparent),
		s.Background(func() s.Color {
			if on.Get() {
				return onBg
			}
			return offBg
		}),
		ui.Animate(transition),
	}
	if p.Invalid {
		attrs = append(attrs,
			s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color {
				if t.Dark {
					return t.Destructive.Alpha(0.5)
				}
				return t.Destructive
			})),
			s.Shadow(s.BoxShadow{Spread: 3, Color: theme.Adaptive(func(t *theme.Tokens) s.Color {
				if t.Dark {
					return t.Destructive.Alpha(0.4)
				}
				return t.Destructive.Alpha(0.2)
			})}),
		)
	}
	if p.Disabled {
		// Disabled already dims by half; another opacity would double it.
		attrs = append(attrs, s.Cursor(s.CursorNotAllowed))
	} else if !p.Invalid {
		attrs = append(attrs, s.FocusVisible(
			s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring })),
			s.Shadow(s.BoxShadow{Spread: 3, Color: theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring.Alpha(0.5) })}),
		))
	}

	track := ui.SwitchBase(on).Style(attrs...).Invalid(p.Invalid).FocusRing(false)
	if p.Title != "" {
		track.Label(p.Title)
	}
	if p.Disabled {
		track.Disabled(true)
	}

	// Nova translates the thumb by its own width minus two pixels, mirrored in
	// right-to-left.
	targetX := thumb - 2
	if direction.RTL() {
		targetX = -targetX
	}
	x := ui.AnimateTo(func() float32 {
		if !on.Get() {
			return 0
		}
		return targetX
	}, thumbMotion)

	thumbOn := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if t.Dark {
			return t.PrimaryForeground
		}
		return t.Background
	})
	thumbOff := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if t.Dark {
			return t.Foreground
		}
		return t.Background
	})
	track.Children(func() {
		ui.Box().Style(
			s.Width(thumb),
			s.Height(thumb),
			s.Radius(thumb/2),
			s.Background(func() s.Color {
				if on.Get() {
					return thumbOn
				}
				return thumbOff
			}),
			s.X(x.Get),
		)
	})
	return track
}
