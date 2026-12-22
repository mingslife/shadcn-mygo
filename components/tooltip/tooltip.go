// Package tooltip is the shadcn/ui Tooltip for MyGo: a small dark tip with
// an arrow, fading in from the anchor's side on hover or keyboard focus.
package tooltip

import (
	"time"

	"github.com/egoist/mygo/ui"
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
func Tooltip(c *ui.Context, anchor ui.Element, text string) ui.Element {
	return TooltipSide(c, anchor, text, SideTop)
}

// TooltipWith is Tooltip with custom content, for a tip that mixes text with
// a key cap or an icon; build the content inside content.
func TooltipWith(c *ui.Context, anchor ui.Element, content func()) ui.Element {
	return TooltipWithSide(c, anchor, SideTop, content)
}

// TooltipSide is Tooltip on the preferred side; it flips if the opposite
// side fits better. Give anchor a Description for assistive technology.
func TooltipSide(c *ui.Context, anchor ui.Element, text string, side Side) ui.Element {
	return TooltipWithSide(c, anchor, side, func() { ui.Text(c, text).SingleLine() })
}

// TooltipWithSide is TooltipSide with custom content. The tooltip itself is
// not read by screen readers; describe its content on the anchor.
func TooltipWithSide(c *ui.Context, anchor ui.Element, side Side, content func()) ui.Element {
	tk := theme.TokensOf(c)
	at, self, motion := sidePlacement(side)
	return ui.TooltipBase(c, anchor, func(tip ui.Element) {
		transition := ui.ElementTransition{
			Duration:     150 * time.Millisecond,
			Ease:         ui.CubicBezier(0.16, 1, 0.3, 1),
			Enter:        &motion,
			Exit:         &motion,
			ExitDuration: 100 * time.Millisecond,
		}
		tip.AttachTo(anchor, at, self).AttachedOrigin().
			Padding(6, 12).Radius(tk.Radius - 2).
			Background(tk.Primary).TextColor(tk.PrimaryForeground).FontSize(12).
			Transition(transition)
		// AttachTo mirrors the margin when it flips the placement.
		switch self {
		case ui.AnchorTop:
			tip.Margin(arrow+4, 0, 0, 0)
		case ui.AnchorRight:
			tip.Margin(0, arrow+4, 0, 0)
		case ui.AnchorLeft:
			tip.Margin(0, 0, 0, arrow+4)
		default:
			tip.Margin(0, 0, arrow+4, 0)
		}
		tip.Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(6).Children(content)
		})
		// DrawOver runs after layout with this frame's anchors (Draw sees
		// the last frame's, unset on the first). The Exit copy replays it
		// in a later pass, so reach the tip through a Handle bound each
		// build, never the captured element.
		var ref ui.Handle
		own := self
		anchorBounds := anchor.Bounds()
		var offsetX, offsetY float32
		haveOffset := false
		tip.Bind(&ref)
		tip.DrawOver(func(p *ui.Painter, r ui.Rect) {
			cur := c.Resolve(ref)
			if cur.Valid() {
				_, own = cur.AttachedAnchors()
				layout := cur.LayoutBounds()
				if anchorBounds.W > 0 && anchorBounds.H > 0 && layout.W > 0 && layout.H > 0 {
					offsetX = anchorBounds.X + anchorBounds.W/2 - layout.X
					offsetY = anchorBounds.Y + anchorBounds.H/2 - layout.Y
					haveOffset = true
				}
			}
			var path ui.Path
			cx := r.X + r.W/2
			cy := r.Y + r.H/2
			// DrawOver can paint into a local animation layer, so translate
			// the window-space offset into the current drawing's box.
			if haveOffset {
				inset := float32(arrow) + max(tk.Radius-2, 0)
				insetX, insetY := min(inset, r.W/2), min(inset, r.H/2)
				cx = r.X + max(insetX, min(offsetX, r.W-insetX))
				cy = r.Y + max(insetY, min(offsetY, r.H-insetY))
			}
			switch own {
			case ui.AnchorBottom: // tip above the anchor: arrow points down
				path.MoveTo(cx-arrow, r.Y+r.H-1).LineTo(cx+arrow, r.Y+r.H-1).LineTo(cx, r.Y+r.H+arrow)
			case ui.AnchorTop: // tip below: arrow points up
				path.MoveTo(cx-arrow, r.Y+1).LineTo(cx+arrow, r.Y+1).LineTo(cx, r.Y-arrow)
			case ui.AnchorRight: // tip left: arrow points right
				path.MoveTo(r.X+r.W-1, cy-arrow).LineTo(r.X+r.W-1, cy+arrow).LineTo(r.X+r.W+arrow, cy)
			case ui.AnchorLeft: // tip right: arrow points left
				path.MoveTo(r.X+1, cy-arrow).LineTo(r.X+1, cy+arrow).LineTo(r.X-arrow, cy)
			default:
				return
			}
			p.FillPath(path.Close(), tk.Primary)
		})
	})
}

// sidePlacement returns the requested attachment and motion towards the
// anchor; Motion.Flip mirrors the latter when the layout flips sides.
func sidePlacement(side Side) (ui.Anchor, ui.Anchor, ui.Motion) {
	m := ui.Motion{Opacity: 0, Scale: 0.95, Flip: true}
	switch side {
	case SideBottom:
		m.Y = -8
		return ui.AnchorBottom, ui.AnchorTop, m
	case SideLeft:
		m.X = 8
		return ui.AnchorLeft, ui.AnchorRight, m
	case SideRight:
		m.X = -8
		return ui.AnchorRight, ui.AnchorLeft, m
	default:
		m.Y = 8
		return ui.AnchorTop, ui.AnchorBottom, m
	}
}
