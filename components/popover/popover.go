// Package popover is the shadcn/ui Popover for MyGo: a panel anchored to a
// trigger, opened by clicking it, closed by clicking outside or Escape.
package popover

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Props struct {
	// Width sets the panel width; 0 fits the content.
	Width float32
	// Align places the panel at the trigger's Start (default) or End.
	Align s.Alignment
	// Radius overrides the panel corner radius; 0 takes the theme's.
	Radius float32
	// Padding overrides the panel padding; 0 takes the default 10.
	Padding float32
}

var entrance = &ui.Transition{
	Animation:    ui.Animation{Duration: 100 * time.Millisecond, Ease: ui.CubicBezier(0.16, 1, 0.3, 1)},
	ExitDuration: 80 * time.Millisecond,
	Opacity:      true,
	Pose:         true,
	Flip:         true,
}

// Popover anchors a panel to anchor while open is true, toggling it when anchor
// is clicked; build the panel's content inside content.
func Popover(anchor ui.Element, open *ui.Signal[bool], p Props, content func()) {
	tk := theme.TokensOf()
	anchor.OnClick(func() {
		open.Set(!open.Peek())
	})
	var opts []ui.Placement
	if p.Align == s.End {
		opts = append(opts, ui.Placement{Side: ui.SideBottom, Align: s.End})
	}
	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		radius, pad := tk.Radius, float32(10)
		if p.Radius > 0 {
			radius = p.Radius
		}
		if p.Padding > 0 {
			pad = p.Padding
		}
		attrs := []s.Attr{
			s.Gap(10),
			s.Padding(pad),
			s.Radius(radius),
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Background })),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
			s.BorderWidth(1),
			s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground.Alpha(0.1) })),
			s.FontSize(14),
			s.Shadow(
				s.BoxShadow{Y: 10, Blur: 15, Spread: -3, Color: s.RGBA(0, 0, 0, 0.1)},
				s.BoxShadow{Y: 4, Blur: 6, Spread: -4, Color: s.RGBA(0, 0, 0, 0.1)},
			),
			s.Enter(s.Y(-4), s.Opacity(0), s.Scale(0.95)),
			s.Exit(s.Y(-4), s.Opacity(0), s.Scale(0.95)),
			ui.Animate(entrance),
		}
		if p.Width > 0 {
			attrs = append(attrs, s.Width(p.Width))
		}
		panel.Style(attrs...)
		panel.Children(content)
	}, opts...)
}
