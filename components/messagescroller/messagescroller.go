// Package messagescroller is the shadcn/ui Message Scroller for MyGo: a
// chat feed that keeps its foot in view while the reader is at the bottom,
// and offers a round button to jump back down after scrolling up.
package messagescroller

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Scroller draws the feed in the room its parent leaves, tracking *s.
// Count is the number of messages (or any version of the content): as it
// changes while the foot shows, the view glides down to keep it in view;
// above it, the jump button appears instead.
func Scroller(c *ui.Context, s *ui.ScrollState, count int, content func()) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Box(c).Fill().Clip()
	// The stickiness follows the reader: at the foot when the last frame
	// ended there, and only then does growth pull the view down.
	atFoot := ui.Local(e, "atFoot", func() bool { return true })
	lastN := ui.Local(e, "lastN", func() int { return -1 })
	wantStick := ui.Local(e, "wantStick", func() bool { return false })
	maxSeen := ui.Local(e, "maxSeen", func() float32 { return -1 })
	if count != *lastN {
		if *lastN < 0 || *atFoot {
			*wantStick = true
		}
		*lastN = count
	}
	*atFoot = s.Y >= s.MaxY-1
	// The glide starts in DrawOver, after the layout that measures the new
	// content: asked during the build, the extent is still the old one and
	// the glide would head for the old foot.
	e.DrawOver(func(pt *ui.Painter, r ui.Rect) {
		if *wantStick && s.MaxY != *maxSeen {
			*wantStick = false
			s.ScrollTo(0, math.MaxFloat32, ui.Animation{Duration: 200 * time.Millisecond})
			pt.AnimationFrame()
		}
		*maxSeen = s.MaxY
	})
	e.Children(func() {
		ui.Scroll(c).TrackScroll(s).FillWidth().FillHeight().Children(content)
		if s.MaxY-s.Y > 24 {
			bar := ui.Row(c).Absolute().Left(0).Right(0).Bottom(16).
				Justify(ui.Center)
			bar.Children(func() {
				btn := ui.ButtonBase(c).Size(32, 32).Center().Radius(999).
					Border(1, tk.Border).Background(tk.Background).
					Shadow(0, 4, 6, -1, ui.RGBA(0, 0, 0, 0.1)).
					Cursor(ui.CursorPointer).FocusRing(false).Label("Scroll to end")
				if btn.Hovered() {
					btn.Background(tk.Muted)
				}
				btn.Children(func() {
					ui.Icon(c, arrowDown).FontSize(16).TextColor(tk.Foreground)
				})
				if btn.Clicked() {
					s.ScrollTo(0, math.MaxFloat32, ui.Smooth)
				}
			})
		}
	})
	return e
}

var arrowDown = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 5v14"/><path d="m19 12-7 7-7-7"/></svg>`))
