// Package progress is the shadcn/ui Progress for MyGo: a rounded track
// filling toward a value between 0 and 100, animating as the value moves.
package progress

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

var fill = ui.Animation{Duration: 300 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)}

// Progress draws the bar at value percent (0..100). Width comes from the
// caller (FillWidth or Width); the track is 8 DIPs tall.
func Progress(c *ui.Context, value float64) ui.Element {
	tk := theme.TokensOf(c)
	v := float32(max(0, min(100, value)))
	track := ui.Box(c).Height(8).Radius(999).
		Background(theme.Over(tk.Background, tk.Primary.Alpha(0.2))).Shrink(0)
	track.Children(func() {
		bar := ui.Box(c).FillHeight().Radius(999).Background(tk.Primary)
		bar.WidthPercent(bar.AnimateTo("v", v, fill))
	})
	return track
}
