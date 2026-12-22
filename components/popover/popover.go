// Package popover is the shadcn/ui Popover for MyGo: a panel anchored to a
// trigger, opened by clicking it, closed by clicking outside or Escape.
package popover

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Side selects the preferred side of the trigger. Inline sides follow the
// current direction; physical left and right do not.
type Side int

const (
	SideBottom Side = iota
	SideTop
	SideLeft
	SideRight
	SideInlineStart
	SideInlineEnd
)

type Props struct {
	// Width sets the panel width; 0 fits the content.
	Width float32
	// Side selects the preferred side; the panel flips to fit the window.
	Side Side
	// Align places the panel at the trigger's Start (default), Center or End.
	Align ui.Align
	// SideOffset is the gap from the trigger; 0 uses 4.
	SideOffset float32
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
		at, self := anchors(p.Side, p.Align, c.Direction())
		offset := p.SideOffset
		if offset == 0 {
			offset = 4
		}
		panel.AttachTo(anchor, at, self).Margin(offset)
		radius, pad := tk.Radius, float32(10)
		if p.Radius > 0 {
			radius = p.Radius
		}
		if p.Padding > 0 {
			pad = p.Padding
		}
		// Reserve room inside the scroll clip for focus rings and shadows.
		// Split the normal padding so the content's inset stays unchanged.
		ringInset := min(pad, float32(4))
		panel.Gap(10).Padding(pad - ringInset).Radius(radius).
			Background(tk.Background).TextColor(tk.Foreground).
			Border(1, tk.Foreground.Alpha(0.1)).FontSize(14).
			Shadow(0, 10, 15, -3, ui.RGBA(0, 0, 0, 0.1)).
			Shadow(0, 4, 6, -4, ui.RGBA(0, 0, 0, 0.1)).
			Transition(entrance)
		// Attached panels can be shorter than their content in a small
		// window; keep that content clipped and reachable by scrolling.
		panel.Children(func() { ui.Scroll(c).Padding(ringInset).Children(content) })
	})
}

func anchors(side Side, align ui.Align, dir ui.Direction) (ui.Anchor, ui.Anchor) {
	switch side {
	case SideInlineStart:
		side = SideLeft
		if dir == ui.RightToLeft {
			side = SideRight
		}
	case SideInlineEnd:
		side = SideRight
		if dir == ui.RightToLeft {
			side = SideLeft
		}
	}
	switch side {
	case SideTop:
		switch align {
		case ui.Start:
			return ui.AnchorTopStart, ui.AnchorBottomStart
		case ui.End:
			return ui.AnchorTopEnd, ui.AnchorBottomEnd
		}
		return ui.AnchorTop, ui.AnchorBottom
	case SideLeft:
		switch align {
		case ui.Start:
			return ui.AnchorTopLeft, ui.AnchorTopRight
		case ui.End:
			return ui.AnchorBottomLeft, ui.AnchorBottomRight
		}
		return ui.AnchorLeft, ui.AnchorRight
	case SideRight:
		switch align {
		case ui.Start:
			return ui.AnchorTopRight, ui.AnchorTopLeft
		case ui.End:
			return ui.AnchorBottomRight, ui.AnchorBottomLeft
		}
		return ui.AnchorRight, ui.AnchorLeft
	default:
		switch align {
		case ui.Start:
			return ui.AnchorBottomStart, ui.AnchorTopStart
		case ui.End:
			return ui.AnchorBottomEnd, ui.AnchorTopEnd
		}
		return ui.AnchorBottom, ui.AnchorTop
	}
}

// Header groups a popover title and description.
func Header(c *ui.Context, content func()) ui.Element {
	return ui.Column(c).FillWidth().Gap(2).Children(content)
}

// Title draws the popover heading.
func Title(c *ui.Context, text string) ui.Element {
	return ui.Text(c, text).FontSize(14).FontWeight(500)
}

// Description draws supporting text under the title.
func Description(c *ui.Context, text string) ui.Element {
	return ui.Text(c, text).FontSize(14).FillWidth().TextColor(theme.TokensOf(c).MutedForeground)
}
