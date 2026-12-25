// Package tooltip is the shadcn/ui Tooltip for MyGo: a small dark tip with
// an arrow, fading in from the anchor's side on hover or keyboard focus.
package tooltip

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/direction"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Side selects the preferred physical side of the anchor.
type Side int

const (
	SideTop Side = iota
	SideBottom
	SideLeft
	SideRight
)

const arrow = 5 // half-width of the arrow triangle

// Tooltip attaches a tip with text to anchor, showing on hover and keyboard
// focus (the theme's TooltipDelay makes it show at once). It goes above the
// anchor, or below where there is no room; the arrow follows the side the
// layout chose. Give anchor a Description for assistive technology.
func Tooltip(anchor ui.Element, text string) ui.Element {
	return TooltipSide(anchor, text, SideTop)
}

// TooltipWith is Tooltip with custom content, for a tip that mixes text with
// a key cap or an icon; build the content inside content.
func TooltipWith(anchor ui.Element, content func()) ui.Element {
	return TooltipWithSideText(anchor, SideTop, " ", content)
}

// TooltipWithText is TooltipWith with the text assistive technology reads for
// the anchor and the tip.
func TooltipWithText(anchor ui.Element, text string, content func()) ui.Element {
	return TooltipWithSideText(anchor, SideTop, text, content)
}

// TooltipSide is Tooltip on the preferred side; it flips if the opposite
// side fits better. Give anchor a Description for assistive technology.
func TooltipSide(anchor ui.Element, text string, side Side) ui.Element {
	return TooltipWithSideText(anchor, side, text, func() { ui.Text(text).Style(s.SingleLine(true)) })
}

// TooltipWithSide is TooltipSide with custom content. The tooltip itself is
// not read by screen readers; describe its content on the anchor.
func TooltipWithSide(anchor ui.Element, side Side, content func()) ui.Element {
	return TooltipWithSideText(anchor, side, " ", content)
}

// TooltipWithSideText is TooltipWithSide with the text the tip reads for the
// anchor, which the tip shows while it is non-empty.
func TooltipWithSideText(anchor ui.Element, side Side, text string, content func()) ui.Element {
	tk := theme.TokensOf()
	rtl := direction.RTL()
	uiSide, motion := sidePlacement(side)
	anchor.TooltipPlacement(ui.Placement{Side: uiSide, Align: s.Center, Offset: arrow + 4})
	ui.TooltipBase(anchor, text, func(tip ui.Element) {
		if rtl {
			tip.Direction(ui.RightToLeft)
		}
		transition := &ui.Transition{
			Animation:    ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(0.16, 1, 0.3, 1)},
			Colors:       true,
			Opacity:      true,
			Pose:         true,
			ExitDuration: 100 * time.Millisecond,
			Flip:         true,
		}
		fg := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Primary })
		ink := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.PrimaryForeground })
		attrs := []s.Attr{
			s.Padding(6, 12), s.Radius(tk.Radius - 2),
			s.Background(fg), s.TextColor(ink), s.FontSize(12),
			ui.Animate(transition),
			s.Enter(s.Opacity(0), s.Scale(0.95), s.X(motion.x), s.Y(motion.y)),
			s.Exit(s.Opacity(0), s.Scale(0.95), s.X(motion.x), s.Y(motion.y)),
		}
		tip.Style(attrs...)
		tip.Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(content)
		})
		// Draw the arrow after layout, pointing back at the anchor from the
		// side the tip went to.
		tip.DrawOver(func(p *ui.Painter, r ui.Rect) {
			own := tip.AttachedPlacement().Side
			var path ui.Path
			cx := r.X + r.W/2
			cy := r.Y + r.H/2
			switch own {
			case ui.SideTop: // tip above the anchor: arrow points down
				path.MoveTo(cx-arrow, r.Y+r.H-1).LineTo(cx+arrow, r.Y+r.H-1).LineTo(cx, r.Y+r.H+arrow)
			case ui.SideBottom: // tip below: arrow points up
				path.MoveTo(cx-arrow, r.Y+1).LineTo(cx+arrow, r.Y+1).LineTo(cx, r.Y-arrow)
			case ui.SideLeft: // tip left: arrow points right
				path.MoveTo(r.X+r.W-1, cy-arrow).LineTo(r.X+r.W-1, cy+arrow).LineTo(r.X+r.W+arrow, cy)
			case ui.SideRight: // tip right: arrow points left
				path.MoveTo(r.X+1, cy-arrow).LineTo(r.X+1, cy+arrow).LineTo(r.X-arrow, cy)
			default:
				return
			}
			p.FillPath(path.Close(), fg)
		})
	})
	return anchor
}

type motion struct{ x, y float32 }

// sidePlacement returns the preferred side and the motion the tip enters and
// leaves with: from the anchor's side.
func sidePlacement(side Side) (ui.Side, motion) {
	switch side {
	case SideBottom:
		return ui.SideBottom, motion{y: -8}
	case SideLeft:
		return ui.SideLeft, motion{x: 8}
	case SideRight:
		return ui.SideRight, motion{x: -8}
	default:
		return ui.SideTop, motion{y: 8}
	}
}
