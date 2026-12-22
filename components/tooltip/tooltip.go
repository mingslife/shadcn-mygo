// Package tooltip is the shadcn/ui Tooltip for MyGo: a small dark tip with
// an arrow, fading in from the anchor's side on hover or keyboard focus.
package tooltip

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// entrance matches shadcn: fade + zoom-in-95 + slide-in-from-bottom-2 over
// the tip's own side.
var entrance = ui.Transition{
	Animation: ui.Animation{
		Duration: 150 * time.Millisecond,
		Ease:     ui.CubicBezier(0.16, 1, 0.3, 1),
	},
	ExitDuration: 100 * time.Millisecond,
	ExitEase:     ui.CubicBezier(0.16, 1, 0.3, 1),
	Opacity:      true,
	Pose:         true,
}

const arrow = 5 // half-width of the arrow triangle

// Tooltip attaches a tip with text to anchor, showing on hover and keyboard
// focus (the theme's TooltipDelay makes it show at once). It goes above the
// anchor, or below where there is no room; the arrow follows the side the
// layout chose. Give anchor a Title for assistive technology.
func Tooltip(anchor ui.Element, text string) ui.Element {
	return tooltipWith(anchor, text, func() { ui.Text(text).Style(s.SingleLine(true)) })
}

// TooltipWith is Tooltip with custom content, for a tip that mixes text with
// a key cap or an icon; build the content inside content.
func TooltipWith(anchor ui.Element, content func()) ui.Element {
	return tooltipWith(anchor, " ", content)
}

func tooltipWith(anchor ui.Element, text string, content func()) ui.Element {
	tk := theme.TokensOf()
	ui.TooltipBase(anchor, text, func(tip ui.Element) {
		tip.Style(
			s.Padding(6, 12),
			s.Radius(tk.Radius-2),
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Primary })),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.PrimaryForeground })),
			s.FontSize(12),
			// Gap of arrow height + 4 between tip and anchor, on whichever
			// side the layout chose (TooltipBase attaches top by default).
			s.Margin(0, 0, arrow+4, 0),
			ui.Animate(&entrance),
			s.Enter(s.Y(8), s.Opacity(0), s.Scale(0.95)),
			s.Exit(s.Y(8), s.Opacity(0), s.Scale(0.95)),
		)
		tip.Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(content)
		})
		var ref ui.Element
		tip.Ref(&ref)
		tip.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if !ref.Valid() {
				return
			}
			var path ui.Path
			cx := r.X + r.W/2
			switch ref.AttachedPlacement().Side {
			case ui.SideTop: // tip above the anchor: arrow points down
				path.MoveTo(cx-arrow, r.Y+r.H-1).LineTo(cx+arrow, r.Y+r.H-1).LineTo(cx, r.Y+r.H+arrow)
			case ui.SideBottom: // tip below: arrow points up
				path.MoveTo(cx-arrow, r.Y+1).LineTo(cx+arrow, r.Y+1).LineTo(cx, r.Y-arrow)
			default:
				return
			}
			p.FillPath(path.Close(), tk.Primary)
		})
	})
	return anchor
}
