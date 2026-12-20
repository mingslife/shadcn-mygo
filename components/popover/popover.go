// Package popover is the shadcn/ui Popover for MyGo: a panel anchored to a
// trigger, opened by clicking it, closed by clicking outside or Escape.
package popover

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Props struct {
	// Width sets the panel width; 0 fits the content.
	Width float32
	// Align places the panel at the trigger's Start (default) or End.
	Align ui.Align
	// Radius overrides the panel corner radius; 0 takes the theme's.
	Radius float32
	// Padding overrides the panel padding; 0 takes the default 10.
	Padding float32
}

var entrance = ui.ElementTransition{
	Duration:     100 * time.Millisecond,
	Ease:         ui.CubicBezier(0.16, 1, 0.3, 1),
	Enter:        &ui.Motion{Y: -4, Opacity: 0, Scale: 0.95, Flip: true},
	Exit:         &ui.Motion{Y: -4, Opacity: 0, Scale: 0.95, Flip: true},
	ExitDuration: 80 * time.Millisecond,
}

// Popover anchors a panel to anchor while *open, toggling it when anchor is
// clicked; build the panel's content inside content.
func Popover(c *ui.Context, anchor ui.Element, open *bool, p Props, content func()) ui.Element {
	tk := theme.TokensOf(c)
	if anchor.Clicked() {
		*open = !*open
	}
	return ui.PopoverBase(c, anchor, open, func(panel ui.Element) {
		if p.Width > 0 {
			panel.Width(p.Width)
		}
		if p.Align == ui.End {
			panel.AttachTo(anchor, ui.AnchorBottomEnd, ui.AnchorTopEnd)
		}
		radius, pad := tk.Radius, float32(10)
		if p.Radius > 0 {
			radius = p.Radius
		}
		if p.Padding > 0 {
			pad = p.Padding
		}
		panel.Gap(10).Padding(pad).Radius(radius).
			Background(tk.Background).TextColor(tk.Foreground).
			Border(1, tk.Foreground.Alpha(0.1)).FontSize(14).
			Shadow(0, 10, 15, -3, ui.RGBA(0, 0, 0, 0.1)).
			Shadow(0, 4, 6, -4, ui.RGBA(0, 0, 0, 0.1)).
			Transition(entrance)
		panel.Children(content)
	})
}
