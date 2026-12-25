// Package popover is the shadcn/ui Popover for MyGo: a panel anchored to a
// trigger, opened by clicking it, closed by clicking outside or Escape.
package popover

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/direction"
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
	Align s.Alignment
	// SideOffset is the gap from the trigger; 0 uses 4.
	SideOffset float32
	// Radius overrides the panel corner radius; 0 takes the theme's.
	Radius float32
	// Padding overrides the panel padding; 0 takes the default 10.
	Padding float32
}

var entrance = &ui.Transition{
	Animation:    ui.Animation{Duration: 100 * time.Millisecond, Ease: ui.CubicBezier(0.16, 1, 0.3, 1)},
	Colors:       true,
	Opacity:      true,
	Pose:         true,
	ExitDuration: 80 * time.Millisecond,
	Flip:         true,
}

// Popover anchors a panel to anchor while open is true, toggling it when
// anchor is clicked; build the panel's content inside content.
func Popover(anchor ui.Element, open *ui.Signal[bool], p Props, content func()) {
	tk := theme.TokensOf()
	rtl := direction.RTL()
	anchor.OnClick(func() {
		open.Update(func(v bool) bool { return !v })
	})
	offset := p.SideOffset
	if offset == 0 {
		offset = 4
	}
	side := p.Side
	if side == SideInlineStart || side == SideInlineEnd {
		if rtl {
			if side == SideInlineStart {
				side = SideRight
			} else {
				side = SideLeft
			}
		} else {
			if side == SideInlineStart {
				side = SideLeft
			} else {
				side = SideRight
			}
		}
	}
	var uiSide ui.Side
	switch side {
	case SideTop:
		uiSide = ui.SideTop
	case SideLeft:
		uiSide = ui.SideLeft
	case SideRight:
		uiSide = ui.SideRight
	default:
		uiSide = ui.SideBottom
	}
	place := ui.Placement{Side: uiSide, Align: p.Align, Offset: offset}

	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		if rtl {
			panel.Direction(ui.RightToLeft)
		}
		// cn-popover-content: bg-popover, rounded-lg, p-2.5, gap-2.5, text-sm,
		// ring-foreground/10 (a spread shadow, so it takes no layout) and
		// shadow-md.
		attrs := []s.Attr{
			s.Gap(10),
			s.Radius(tk.Radius),
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Popover })),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
			s.FontSize(14),
			s.Shadow(
				s.BoxShadow{Spread: 1, Color: theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground.Alpha(0.1) })},
				s.BoxShadow{Y: 4, Blur: 6, Spread: -1, Color: s.RGBA(0, 0, 0, 0.1)},
				s.BoxShadow{Y: 2, Blur: 4, Spread: -2, Color: s.RGBA(0, 0, 0, 0.1)},
			),
			ui.Animate(entrance),
			s.Enter(s.Opacity(0), s.Y(-4), s.Scale(0.95)),
			s.Exit(s.Opacity(0), s.Y(-4), s.Scale(0.95)),
		}
		radius, pad := tk.Radius, float32(10)
		if p.Radius > 0 {
			radius = p.Radius
		}
		if p.Padding > 0 {
			pad = p.Padding
		}
		attrs = append(attrs, s.Radius(radius))
		// Reserve room inside the scroll clip for focus rings and shadows.
		// Split the normal padding so the content's inset stays unchanged.
		ringInset := min(pad, float32(4))
		attrs = append(attrs, s.Padding(pad-ringInset))
		if p.Width > 0 {
			attrs = append(attrs, s.Width(p.Width))
		}
		panel.Style(attrs...)
		// Attached panels can be shorter than their content in a small
		// window; keep that content clipped and reachable by scrolling.
		panel.Children(func() {
			ui.ScrollView().Style(s.Padding(ringInset)).Children(content)
		})
	}, place)
}

// Header groups a popover title and description.
func Header(content func()) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(content)
}

// Title draws the popover heading.
func Title(text string) ui.Element {
	return ui.Text(text).Style(s.FontSize(14), s.FontWeight(500))
}

// Description draws the muted explanation under Title.
func Description(text string) ui.Element {
	return ui.Text(text).Style(s.FontSize(14), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })))
}
