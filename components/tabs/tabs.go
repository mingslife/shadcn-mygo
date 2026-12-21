// Package tabs is the shadcn/ui Tabs for MyGo: a segmented list choosing
// selected among n tabs, on a muted rounded track.
package tabs

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

var transition = &ui.Transition{
	Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)},
	Colors:    true,
	Shadow:    true,
}

// Tabs draws the list; selected is the chosen index signal.
func Tabs(selected *ui.Signal[int], labels []string) ui.Element {
	tk := theme.TokensOf()
	parts := ui.TabsBase(selected)
	parts.List.Style(
		s.Gap(2),
		s.Padding(3),
		s.Radius(tk.Radius),
		s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted })),
		s.NoShrink(true),
		s.AlignSelf(s.Start),
	)
	parts.List.Children(func() {
		for i, label := range labels {
			i, label := i, label
			tab := parts.Tab().Style(
				s.Padding(4, 12),
				s.Radius(tk.Radius-2),
				s.Cursor(s.CursorPointer),
				s.Background(func() s.Color {
					if selected.Get() == i {
						return theme.TokensOf().Background
					}
					return s.Transparent
				}),
				s.Shadow(func() s.BoxShadow {
					if selected.Get() == i {
						return s.BoxShadow{Y: 1, Blur: 3, Color: s.RGBA(0, 0, 0, 0.1)}
					}
					return s.BoxShadow{}
				}),
				ui.Animate(transition),
			)
			tab.Children(func() {
				ui.Text(label).Style(
					s.SingleLine(true),
					s.FontSize(14),
					s.FontWeight(500),
					s.TextColor(func() s.Color {
						t := theme.TokensOf()
						if selected.Get() == i {
							return t.Foreground
						}
						return t.MutedForeground
					}),
				)
			})
		}
	})
	return parts.List
}
