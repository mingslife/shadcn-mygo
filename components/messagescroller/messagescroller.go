// Package messagescroller is the shadcn/ui Message Scroller for MyGo: a chat
// transcript that anchors new turns near the top, follows streamed output
// while the reader is at the live edge, keeps the reader's place when history
// is prepended, and jumps to any row.
package messagescroller

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Position is where a transcript opens.
type Position int

const (
	// End opens at the latest message.
	End Position = iota
	// Start opens at the first message.
	Start
	// LastAnchor opens at the last anchored turn with a peek of the row
	// above it; without an anchor it falls back to End.
	LastAnchor
)

// Props configures the transcript's scroll behavior.
type Props struct {
	// Count is the number of rows (or any version of the content): its
	// growth drives follow-output.
	Count int
	// Default is the opening position; End by default.
	Default Position
	// Peek keeps this many DIPs of the row above a newly anchored turn
	// visible; 0 uses 64.
	Peek float32
	// AutoScroll follows the live edge: growth glides the view down while
	// the reader sits at the foot. Off keeps the view put.
	AutoScroll bool
	// PreserveOnPrepend holds the visible row in place when older rows are
	// prepended above it.
	PreserveOnPrepend bool
	// NoButton hides the round jump-to-end control.
	NoButton bool
	// FadeSurface is the opaque surface behind the viewport. Nil uses the
	// theme background. Set it when the surrounding surface has another color.
	FadeSurface *ui.Color
	// FadeMask uses a true alpha mask for translucent or nonuniform surfaces.
	// It is more expensive than the default surface-colored gradient.
	FadeMask bool
}

// Scroller draws the feed in the room its parent leaves, tracking *s, with
// follow-output on: as count changes while the foot shows, the view glides
// down to keep it in view; above it, the jump button appears instead.
func Scroller(c *ui.Context, s *ui.ScrollState, count int, content func()) ui.Element {
	return With(c, s, Props{Count: count, AutoScroll: true, PreserveOnPrepend: true}, content)
}

// feed holds one transcript's measured rows and pending scroll work. Positions
// are the previous frame's window coordinates: the layout of the frame being
// built is not known until it paints, so scroll work waits a frame in DrawOver.
type feed struct {
	s       *ui.ScrollState
	peek    float32
	order   []string
	anchors map[string]bool
	tops    map[string]float32
	bots    map[string]float32
	// winTops/winBots are the same rows in window coordinates, for the
	// visibility queries, which compare against the viewport directly.
	winTops map[string]float32
	winBots map[string]float32
	vtop    float32
	height  float32

	lastOrder []string
	prevTops  map[string]float32
	lastCount int
	applied   bool
	initWait  int
	atFoot    bool
	following bool
	maxSeen   float32
	// measuredY is the offset the layout being read was painted at — the
	// previous build's offset, since LayoutBounds returns the last layout —
	// so content coordinates stay put while the view moves.
	measuredY float32
	prevY     float32

	wantStick  bool
	wantAnchor string
	wantJump   string
}

var feeds = map[*ui.ScrollState]*feed{}

// Release discards the measurements associated with a scroll state. Call it
// on the UI thread when a transcript is permanently removed or reset.
// It does not modify the caller's scroll state.
func Release(s *ui.ScrollState) {
	delete(feeds, s)
}

// current is the feed being built, so Item registers into it.
var current *feed

// With is Scroller with Props.
func With(c *ui.Context, s *ui.ScrollState, p Props, content func()) ui.Element {
	tk := theme.TokensOf(c)
	f := feeds[s]
	if f == nil {
		f = &feed{
			s: s, anchors: map[string]bool{}, tops: map[string]float32{},
			bots: map[string]float32{}, prevTops: map[string]float32{},
			winTops: map[string]float32{}, winBots: map[string]float32{},
			lastCount: -1, atFoot: true, maxSeen: -1,
		}
		feeds[s] = f
	}
	f.peek = p.Peek
	if f.peek <= 0 {
		f.peek = 64
	}
	e := ui.Box(c).Fill().Clip()

	if p.Count != f.lastCount {
		if (f.lastCount < 0 && p.Default == End) || (f.lastCount >= 0 && p.AutoScroll && f.atFoot) {
			f.wantStick = true
		}
		f.lastCount = p.Count
	}
	f.atFoot = s.Y >= s.MaxY-1
	if f.atFoot {
		f.following = true
	} else if !s.Scrolling() {
		f.following = false
	}
	f.measuredY = f.prevY

	prev := current
	current = f
	f.order = f.order[:0]
	e.Children(func() {
		viewport := ui.Scroll(c).TrackScroll(s).FillWidth().FillHeight().Children(content)
		fadeSize := func(h float32) float32 {
			remaining := max(0, min(1, (s.MaxY-s.Y)/96))
			reveal := remaining * remaining * (3 - 2*remaining)
			return min(0.12*h, 40) * reveal
		}
		// A real mask composites every row separately. On a solid surface a
		// small gradient drawn over the bottom looks the same at lower cost.
		if p.FadeMask {
			if h := viewport.Bounds().H; h > 0 {
				size := fadeSize(h)
				if size > 0 {
					viewport.MaskLinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
						{Color: ui.RGB(0, 0, 0), At: 0},
						{Color: ui.RGB(0, 0, 0), At: 1 - size/h},
						{Color: ui.Transparent, At: 1},
					}})
				}
			}
		} else {
			surface := tk.Background
			if p.FadeSurface != nil {
				surface = *p.FadeSurface
			}
			viewport.DrawOver(func(pt *ui.Painter, r ui.Rect) {
				size := fadeSize(r.H)
				if size <= 0 {
					return
				}
				pt.FillGradient(ui.Rect{X: r.X, Y: r.Y + r.H - size, W: r.W, H: size}, ui.LinearGradient{
					From: surface.Alpha(0), To: surface, Angle: 180,
				}, 0)
			})
		}
		if !p.NoButton && s.MaxY-s.Y > 24 {
			jumpButton(c, tk, s, f)
		}
	})
	e.DrawOver(func(pt *ui.Painter, r ui.Rect) {
		f.vtop, f.height = r.Y, r.H
		f.settle(pt, p)
	})

	// History prepended above the reader: shift the view by the height added
	// above the row that was first, so that row stays where it was.
	if p.PreserveOnPrepend && f.applied && len(f.lastOrder) > 0 && len(f.order) > len(f.lastOrder) &&
		f.order[0] != f.lastOrder[0] && contains(f.order, f.lastOrder[0]) {
		held := f.lastOrder[0]
		if now, ok := f.tops[held]; ok {
			if before, ok := f.prevTops[held]; ok && now != before {
				s.Y = max(0, s.Y+(now-before))
				f.wantStick = false
			}
		}
	}

	f.prevY = s.Y
	for k, v := range f.tops {
		f.prevTops[k] = v
	}
	f.lastOrder = append(f.lastOrder[:0], f.order...)
	current = prev
	return e
}

// settle runs the pending scroll work after the layout, where the row
// positions of the frame just built are readable.
func (f *feed) settle(pt *ui.Painter, p Props) {
	s := f.s
	if !f.applied && f.height > 0 && len(f.order) > 0 {
		anchor := f.lastAnchor()
		_, anchorMeasured := f.tops[anchor]
		// Bounds are from the preceding layout. After a reset, wait for a
		// layout using this scroll state before selecting the opening row.
		needsMeasurement := len(f.tops) == 0 || (p.Default == LastAnchor && anchor != "" && !anchorMeasured)
		if needsMeasurement && f.initWait < 3 {
			f.initWait++
			pt.AnimationFrame()
			return
		}
	}
	if !f.applied && f.height > 0 && len(f.tops) > 0 {
		f.applied = true
		switch p.Default {
		case Start:
			s.Y = 0
			f.wantStick = false
			f.following = false
		case LastAnchor:
			if top, ok := f.tops[f.lastAnchor()]; ok {
				s.Y = max(0, top-f.peek)
				f.wantStick = false
				f.following = false
			} else {
				s.Y = math.MaxFloat32
			}
		default:
			s.Y = math.MaxFloat32
		}
		pt.AnimationFrame()
		return
	}

	// A newly appended anchor moves near the top, keeping a peek above it.
	if f.wantAnchor != "" {
		if top, ok := f.tops[f.wantAnchor]; ok {
			f.wantAnchor = ""
			f.wantStick = false
			f.following = false
			s.ScrollTo(0, max(0, top-f.peek), ui.Animation{Duration: 200 * time.Millisecond})
			pt.AnimationFrame()
			return
		}
	}
	if f.wantJump != "" {
		if top, ok := f.tops[f.wantJump]; ok {
			f.wantJump = ""
			f.wantStick = false
			f.following = false
			s.ScrollTo(0, max(0, top), ui.Animation{Duration: 200 * time.Millisecond})
			pt.AnimationFrame()
			return
		}
		f.wantJump = ""
	}
	// Layout can increase MaxY while a streamed row grows without changing
	// Count. Follow only if the reader was at the old end and has not moved
	// away during this frame.
	if p.AutoScroll && f.maxSeen >= 0 && s.MaxY > f.maxSeen+0.5 &&
		(f.atFoot && s.Y >= f.maxSeen-1 || f.following && s.Scrolling()) {
		f.wantStick = true
	}
	if f.wantStick && s.MaxY != f.maxSeen {
		f.wantStick = false
		f.following = true
		s.ScrollTo(0, math.MaxFloat32, ui.Animation{Duration: 200 * time.Millisecond})
		pt.AnimationFrame()
	}
	f.maxSeen = s.MaxY
}

func jumpButton(c *ui.Context, tk *theme.Tokens, s *ui.ScrollState, f *feed) {
	bar := ui.Row(c).Absolute().Left(0).Right(0).Bottom(16).Justify(ui.Center)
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
			f.wantStick = true
			s.ScrollTo(0, math.MaxFloat32, ui.Smooth)
		}
	})
}

// Item draws one transcript row and registers it under id, so the scroller
// can anchor, preserve and jump to it. Anchor marks the row that starts a
// turn, as scrollAnchor.
func Item(c *ui.Context, id string, anchor bool, content func()) ui.Element {
	e := ui.Column(c).FillWidth().Shrink(0)
	e.Children(content)
	f := current
	if f == nil {
		return e
	}
	f.order = append(f.order, id)
	f.anchors[id] = anchor
	if r := e.LayoutBounds(); f.height > 0 && r.H > 0 {
		// Content coordinates: window position minus the viewport's top plus
		// the offset it was read at, so scrolling does not move them.
		top := r.Y - f.vtop + f.measuredY
		f.tops[id], f.bots[id] = top, top+r.H
		f.winTops[id], f.winBots[id] = r.Y, r.Y+r.H
	}
	// An appended anchor asks for the anchor scroll.
	if f.applied && anchor && len(f.lastOrder) > 0 && !contains(f.lastOrder, id) {
		f.wantAnchor = id
	}
	return e
}

func (f *feed) lastAnchor() string {
	id := ""
	for _, x := range f.order {
		if f.anchors[x] {
			id = x
		}
	}
	return id
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

// ScrollToMessage glides the row under id to the top of the viewport, as
// scrollToMessage; it reports false when the row is not mounted.
func ScrollToMessage(s *ui.ScrollState, id string) bool {
	f := feeds[s]
	if f == nil {
		return false
	}
	if _, ok := f.tops[id]; !ok || !contains(f.order, id) {
		return false
	}
	f.wantJump = id
	return true
}

// ScrollToEnd glides to the latest row and re-engages follow-output.
func ScrollToEnd(s *ui.ScrollState) {
	if f := feeds[s]; f != nil {
		f.wantStick = true
		f.maxSeen = -1
	}
	s.ScrollTo(0, math.MaxFloat32, ui.Smooth)
}

// ScrollToStart glides to the first row.
func ScrollToStart(s *ui.ScrollState) {
	if f := feeds[s]; f != nil {
		f.following = false
	}
	s.ScrollTo(0, 0, ui.Smooth)
}

// CurrentAnchor reports the anchored turn the reader is in: the last anchor
// at or above the viewport's top, as currentAnchorId.
func CurrentAnchor(s *ui.ScrollState) string {
	f := feeds[s]
	if f == nil {
		return ""
	}
	id, first := "", ""
	for _, x := range f.order {
		if !f.anchors[x] {
			continue
		}
		if first == "" {
			first = x
		}
		if f.winTops[x] <= f.vtop+1 {
			id = x
		}
	}
	if id == "" {
		// Above the first turn the reader is still in it.
		return first
	}
	return id
}

// Visible reports the rows on screen in document order, as visibleMessageIds.
func Visible(s *ui.ScrollState) []string {
	f := feeds[s]
	if f == nil {
		return nil
	}
	var out []string
	for _, x := range f.order {
		if f.winBots[x] > f.vtop && f.winTops[x] < f.vtop+f.height {
			out = append(out, x)
		}
	}
	return out
}

var arrowDown = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 5v14"/><path d="m19 12-7 7-7-7"/></svg>`))
