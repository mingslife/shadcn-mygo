// Package tooltip is the shadcn/ui Tooltip for MyGo: a small dark tip with
// an arrow, fading in from the anchor's side on hover or keyboard focus.
package tooltip

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

var entrance = &ui.Transition{
	Animation:    ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(0.16, 1, 0.3, 1)},
	ExitDuration: 100 * time.Millisecond,
	Opacity:      true,
	Pose:         true,
	Flip:         true,
}

const arrow = 5 // half-width of the arrow triangle

// Tooltip attaches a tip with text to anchor, showing on hover and keyboard
// focus.
func Tooltip(anchor ui.Element, text string) {
	tk := theme.TokensOf()
	ui.TooltipBase(anchor, text, func(tip ui.Element) {
		tip.Style(
			s.Padding(6, 12),
			s.Radius(tk.Radius-2),
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Primary })),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.PrimaryForeground })),
			s.FontSize(12),
			s.Margin(0, 0, arrow+4, 0),
			s.Enter(s.Y(8), s.Opacity(0), s.Scale(0.95)),
			s.Exit(s.Y(8), s.Opacity(0), s.Scale(0.95)),
			ui.Animate(entrance),
		)
		tip.Children(func() { ui.Text(text).Style(s.SingleLine(true)) })
		tip.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if !tip.Valid() {
				return
			}
			side := tip.AttachedPlacement().Side
			var path ui.Path
			cx := r.X + r.W/2
			switch side {
			case ui.SideTop: // tip above the anchor: arrow points down
				path.MoveTo(cx-arrow, r.Y+r.H-1).LineTo(cx+arrow, r.Y+r.H-1).LineTo(cx, r.Y+r.H+arrow)
			case ui.SideBottom: // tip below: arrow points up
				path.MoveTo(cx-arrow, r.Y+1).LineTo(cx+arrow, r.Y+1).LineTo(cx, r.Y-arrow)
			default:
				return
			}
			p.FillPath(path.Close(), theme.TokensOf().Primary)
		})
	})
}
