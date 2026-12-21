// Package messagescroller is the shadcn/ui Message Scroller for MyGo: a
// chat feed that keeps its foot in view while the reader is at the bottom,
// and offers a round button to jump back down after scrolling up.
package messagescroller

import (
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Scroller draws the feed in the room its parent leaves, tracking s.
// count is the number of messages (or any version of the content): as it
// changes while the foot shows, the view glides down to keep it in view;
// above it, the jump button appears instead.
func Scroller(s *ui.ScrollState, count *ui.Signal[int], content func()) ui.Element {
	e := ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Clip))

	atFoot := true
	wantStick := false
	maxSeen := float32(-1)
	lastN := -1

	if count != nil {
		ui.Effect(func() {
			n := count.Get()
			if n != lastN {
				if lastN < 0 || atFoot {
					wantStick = true
				}
				lastN = n
			}
		})
	}
	ui.Effect(func() {
		atFoot = s.Y() >= s.MaxY()-1
	})

	// The glide starts in DrawOver, after the layout that measures the new
	// content.
	e.DrawOver(func(pt *ui.Painter, r ui.Rect) {
		curMax := s.MaxY()
		if wantStick && curMax != maxSeen {
			wantStick = false
			s.ScrollTo(0, math.MaxFloat32, ui.Animation{Duration: 200 * time.Millisecond})
			pt.AnimationFrame()
		}
		maxSeen = curMax
	})

	e.Children(func() {
		ui.ScrollView().TrackScroll(s).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(content)
		ui.Show(func() bool { return s.MaxY()-s.Y() > 24 }, func() {
			bar := ui.Row().Style(style.Position(style.Absolute), style.Left(0), style.Right(0), style.Bottom(16), style.Justify(style.Center))
			bar.Children(func() {
				btn := ui.ButtonBase().Style(
					style.Width(32), style.Height(32), style.Align(style.Center), style.Justify(style.Center),
					style.Radius(999), style.BorderWidth(1),
					style.BorderColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Border })),
					style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Background })),
					style.Shadow(style.BoxShadow{X: 0, Y: 4, Blur: 6, Spread: -1, Color: style.RGBA(0, 0, 0, 0.1)}),
					style.Cursor(style.CursorPointer),
					style.Hover(style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Muted }))),
				).FocusRing(false).Label("Scroll to end")
				btn.Children(func() {
					ui.Icon(arrowDown).Style(
						style.FontSize(16),
						style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })),
					)
				})
				btn.OnClick(func() {
					s.ScrollTo(0, math.MaxFloat32, ui.Smooth)
				})
			})
		})
	})
	return e
}

var arrowDown = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 5v14"/><path d="m19 12-7 7-7-7"/></svg>`))
