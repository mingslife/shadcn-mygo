// Package switchui is the shadcn/ui Switch for MyGo: a sliding thumb on a
// track bound to the caller's bool. (Named switchui because switch is a Go
// keyword; import it as switchui or alias it.)
package switchui

import (
	"time"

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

var transition = ui.ElementTransition{
	Duration: 150 * time.Millisecond,
	Ease:     ui.CubicBezier(0.4, 0, 0.2, 1),
	Colors:   true,
}

var thumbMotion = ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)}

// Switch draws a track toggling *on with a sliding thumb. Changed reports
// the flip.
func Switch(c *ui.Context, on *bool, p Props) ui.Element {
	tk := theme.TokensOf(c)
	w, h, thumb := float32(32), float32(18.4), float32(16)
	if p.Size == Small {
		w, h, thumb = 24, 14, 12
	}

	track := ui.SwitchBase(c, on).Size(w, h).Padding(1.2).
		Radius(999).Cursor(ui.CursorPointer).
		FocusRing(false).Transition(transition)
	if p.Title != "" {
		track.Label(p.Title)
	}

	bg := tk.Input
	if tk.Dark {
		bg = theme.Over(tk.Background, tk.Input.Alpha(0.8))
	}
	if *on {
		bg = tk.Primary
	}
	if p.Disabled {
		track.Disabled(true).Opacity(0.5)
	}
	track.Background(bg).Border(1, ui.Transparent)
	if !p.Disabled && track.FocusVisible() {
		track.Border(1, tk.Ring).Shadow(0, 0, 0, 3, tk.Ring.Alpha(0.5))
	}

	thumbBg := tk.Background
	if tk.Dark {
		if *on {
			thumbBg = tk.PrimaryForeground
		} else {
			thumbBg = tk.Foreground
		}
	}
	targetX := float32(0)
	if *on {
		// The border also takes up space alongside the track's padding.
		targetX = w - thumb - 2.4 - 2
		if c.Direction() == ui.RightToLeft {
			targetX = -targetX
		}
	}
	track.Children(func() {
		t := ui.Box(c).Size(thumb, thumb).Radius(thumb / 2).Background(thumbBg)
		t.Translate(t.AnimateTo("x", targetX, thumbMotion), 0)
	})
	return track
}
