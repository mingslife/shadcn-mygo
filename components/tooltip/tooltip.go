// Package tooltip is the shadcn/ui Tooltip for MyGo: a small dark tip with
// an arrow, fading in from the anchor's side on hover or keyboard focus.
package tooltip

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// entrance matches shadcn: fade + zoom-in-95 + slide-in-from-bottom-2 over
// the tip's own side, mirrored by Flip when the layout puts it below.
var entrance = ui.ElementTransition{
	Duration: 150 * time.Millisecond,
	Ease:     ui.CubicBezier(0.16, 1, 0.3, 1),
	Enter: &ui.Motion{
		Y:       8,
		Opacity: 0,
		Scale:   0.95,
		Flip:    true,
	},
	Exit: &ui.Motion{
		Y:       8,
		Opacity: 0,
		Scale:   0.95,
		Flip:    true,
	},
	ExitDuration: 100 * time.Millisecond,
}

const arrow = 5 // half-width of the arrow triangle

// Tooltip attaches a tip with text to anchor, showing on hover and keyboard
// focus (the theme's TooltipDelay makes it show at once). It goes above the
// anchor, or below where there is no room; the arrow follows the side the
// layout chose. Give anchor a Title for assistive technology.
func Tooltip(c *ui.Context, anchor ui.Element, text string) ui.Element {
	return TooltipWith(c, anchor, func() { ui.Text(c, text).SingleLine() })
}

// TooltipWith is Tooltip with custom content, for a tip that mixes text with
// a key cap or an icon; build the content inside content.
func TooltipWith(c *ui.Context, anchor ui.Element, content func()) ui.Element {
	tk := theme.TokensOf(c)
	return ui.TooltipBase(c, anchor, func(tip ui.Element) {
		tip.Padding(6, 12).Radius(tk.Radius-2).
			Background(tk.Primary).TextColor(tk.PrimaryForeground).FontSize(12).
			// Gap of arrow height + 4 between tip and anchor, on whichever
			// side the layout chose (TooltipBase attaches top by default).
			Margin(0, 0, arrow+4, 0).
			Transition(entrance)
		tip.Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(6).Children(content)
		})
		// DrawOver runs after layout with this frame's anchors (Draw sees
		// the last frame's, unset on the first). The Exit copy replays it
		// in a later pass, so reach the tip through a Handle bound each
		// build, never the captured element.
		var ref ui.Handle
		tip.Bind(&ref)
		tip.DrawOver(func(p *ui.Painter, r ui.Rect) {
			cur := c.Resolve(ref)
			if !cur.Valid() {
				return
			}
			_, own := cur.AttachedAnchors()
			var path ui.Path
			cx := r.X + r.W/2
			switch own {
			case ui.AnchorBottom: // tip above the anchor: arrow points down
				path.MoveTo(cx-arrow, r.Y+r.H-1).LineTo(cx+arrow, r.Y+r.H-1).LineTo(cx, r.Y+r.H+arrow)
			case ui.AnchorTop: // tip below: arrow points up
				path.MoveTo(cx-arrow, r.Y+1).LineTo(cx+arrow, r.Y+1).LineTo(cx, r.Y-arrow)
			default:
				return
			}
			p.FillPath(path.Close(), tk.Primary)
		})
	})
}
