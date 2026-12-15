// Package tabs is the shadcn/ui Tabs for MyGo: a segmented list choosing
// *selected among n tabs, on a muted rounded track.
package tabs

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

var transition = ui.ElementTransition{
	Duration: 150 * time.Millisecond,
	Ease:     ui.CubicBezier(0.4, 0, 0.2, 1),
	Colors:   true,
	Shadows:  true,
}

// Tabs draws the list; *selected is the chosen index. Changed on the
// returned list reports a new choice.
func Tabs(c *ui.Context, selected *int, labels []string) ui.Element {
	tk := theme.TokensOf(c)
	parts := ui.TabsBase(c, selected, len(labels))
	parts.List.Gap(2).Padding(3).Radius(tk.Radius).Background(tk.Muted).Shrink(0).AlignSelf(ui.Start)
	parts.List.Children(func() {
		for i, label := range labels {
			tab := parts.Tab(i).Padding(4, 12).Radius(tk.Radius - 2).
				Cursor(ui.CursorPointer).Transition(transition)
			fg := tk.MutedForeground
			if i == *selected {
				tab.Background(tk.Background).
					Shadow(0, 1, 3, 0, ui.RGBA(0, 0, 0, 0.1)).
					Shadow(0, 1, 2, -1, ui.RGBA(0, 0, 0, 0.1))
				fg = tk.Foreground
			}
			tab.Children(func() {
				ui.Text(c, label).SingleLine().FontSize(14).FontWeight(500).TextColor(fg)
			})
		}
	})
	return parts.List
}
