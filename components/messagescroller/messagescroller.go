// Package messagescroller is the shadcn/ui Message Scroller for MyGo: a chat
// transcript that anchors new turns near the top, follows streamed output
// while the reader is at the live edge, keeps the reader's place when history
// is prepended, and jumps to any row.
package messagescroller

import (
	"math"
	"time"

	"github.com/egoist/mygo/style"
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
	Count *ui.Signal[int]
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
	FadeSurface *style.Color
	// FadeMask uses a true alpha mask for translucent or nonuniform surfaces.
	// It is more expensive than the default surface-colored gradient.
	FadeMask bool
}

// row is one registered transcript row.
type row struct {
	id     string
	anchor bool
	el     ui.Element
}

// feed holds one transcript's measured rows and pending scroll work. Positions
// are content coordinates: window position minus the viewport's top plus the
// scroll offset the layout was read at.
type feed struct {
	s    *ui.ScrollState
	peek float32

	rows []*row
	byID map[string]*row
	// passRows and passSeen hold the rows of the build pass in progress, in
	// document order, so rebuilt content reorders without duplicating.
	passRows []*row
	passSeen map[string]bool
	tops     map[string]float32
	bots     map[string]float32
	// winTops/winBots are the same rows in window coordinates, for the
	// visibility queries, which compare against the viewport directly.
	winTops map[string]float32
	winBots map[string]float32
	vtop    float32
	height  float32

	viewport    ui.Element
	hasViewport bool

	lastOrder []string
	prevTops  map[string]float32
	lastCount int
	applied   bool
	initWait  int
	atFoot    bool
	following bool
	maxSeen   float32

	wantStick  bool
	wantAnchor string
	wantJump   string
}

var feeds = map[*ui.ScrollState]*feed{}

// current is the feed being built, so Item registers into it.
var current *feed

// Release discards the measurements associated with a scroll state. Call it
// on the UI thread when a transcript is permanently removed or reset.
// It does not modify the caller's scroll state.
func Release(s *ui.ScrollState) {
	delete(feeds, s)
}

// Scroller draws the feed in the room its parent leaves, tracking s, with
// follow-output on: as count changes while the foot shows, the view glides
// down to keep it in view; above it, the jump button appears instead.
func Scroller(s *ui.ScrollState, count *ui.Signal[int], content func()) ui.Element {
	return With(s, Props{Count: count, AutoScroll: true, PreserveOnPrepend: true}, content)
}

// With is Scroller with Props.
func With(s *ui.ScrollState, p Props, content func()) ui.Element {
	tk := theme.TokensOf()
	f := feeds[s]
	if f == nil {
		f = &feed{
			s: s, byID: map[string]*row{}, tops: map[string]float32{},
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
	f.wantStick = false
	f.wantAnchor = ""
	f.applied = false
	f.initWait = 0
	f.hasViewport = false

	e := ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Clip))

	prev := current
	current = f
	f.rows = f.rows[:0]
	f.byID = map[string]*row{}
	e.Children(func() {
		viewport := ui.ScrollView().TrackScroll(s).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(content)
		f.viewport, f.hasViewport = viewport, true
		fadeSize := func(h float32) float32 {
			remaining := max(0, min(1, (s.MaxY()-s.Y())/96))
			reveal := remaining * remaining * (3 - 2*remaining)
			return min(0.12*h, 40) * reveal
		}
		// A real mask composites every row separately. On a solid surface a
		// small gradient drawn over the bottom looks the same at lower cost.
		if p.FadeMask {
			viewport.Mask(ui.Mask{Image: ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
				{Color: style.RGB(0, 0, 0), At: 0},
				{Color: style.RGB(0, 0, 0), At: 0.9},
				{Color: style.Transparent, At: 1},
			}}})
		} else {
			surface := theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Background })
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
		if !p.NoButton {
			ui.Show(func() bool { return s.MaxY()-s.Y() > 24 }, func() {
				jumpButton(tk, s, f)
			})
		}
	})
	current = prev

	// Follow-output and the foot flag follow the count and the scroll
	// position.
	if p.Count != nil {
		ui.Effect(func() {
			n := p.Count.Get()
			if n != f.lastCount {
				if (f.lastCount < 0 && p.Default == End) || (f.lastCount >= 0 && p.AutoScroll && f.atFoot) {
					f.wantStick = true
					e.Repaint()
				}
				f.lastCount = n
			}
		})
	}
	ui.Effect(func() {
		f.atFoot = s.Y() >= s.MaxY()-1
		if f.atFoot {
			f.following = true
		} else if !s.Scrolling() {
			f.following = false
		}
	})

	// History prepended above the reader: shift the view by the height added
	// above the row that was first, so that row stays where it was.
	if p.PreserveOnPrepend && len(f.lastOrder) > 0 && len(f.rows) > len(f.lastOrder) &&
		f.rows[0].id != f.lastOrder[0] && contains(f.order(), f.lastOrder[0]) {
		held := f.lastOrder[0]
		if before, ok := f.prevTops[held]; ok {
			if now, ok := f.tops[held]; ok && now != before {
				s.ScrollTo(0, max(0, s.Y()+now-before))
			}
		}
	}
	f.prevTops = map[string]float32{}
	for k, v := range f.tops {
		f.prevTops[k] = v
	}
	f.lastOrder = f.lastOrder[:0]
	for _, r := range f.liveRows() {
		f.lastOrder = append(f.lastOrder, r.id)
	}

	e.DrawOver(func(pt *ui.Painter, r ui.Rect) {
		f.vtop, f.height = r.Y, r.H
		f.measure()
		f.settle(pt, p)
	})
	return e
}

// liveRows drops rows whose elements left the window, keeping the rest in
// registration order: rebuilding content (a streaming reply, say) then keeps
// each row's measurements without piling up stale entries.
func (f *feed) liveRows() []*row {
	out := f.rows[:0]
	for _, r := range f.rows {
		if r.el.Valid() {
			out = append(out, r)
		} else if f.byID[r.id] == r {
			delete(f.byID, r.id)
		}
	}
	f.rows = out
	return out
}

func (f *feed) order() []string {
	rows := f.liveRows()
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.id
	}
	return out
}

// measure refreshes each row's content and window coordinates from the last
// layout.
func (f *feed) measure() {
	if !f.hasViewport {
		return
	}
	vr := f.viewport.LayoutBounds()
	if vr.H > 0 {
		f.vtop, f.height = vr.Y, vr.H
	}
	scrollY := f.s.Y()
	for _, r := range f.liveRows() {
		rb := r.el.LayoutBounds()
		if rb.H <= 0 {
			continue
		}
		top := rb.Y - f.vtop + scrollY
		f.tops[r.id], f.bots[r.id] = top, top+rb.H
		f.winTops[r.id], f.winBots[r.id] = rb.Y, rb.Y+rb.H
	}
}

// settle runs the pending scroll work after the layout, where the row
// positions of the frame just built are readable.
func (f *feed) settle(pt *ui.Painter, p Props) {
	s := f.s
	if f.height <= 0 {
		return
	}
	if !f.applied {
		anchor := f.lastAnchor()
		_, anchorMeasured := f.tops[anchor]
		// Bounds are from the preceding layout. After a reset, wait for a
		// layout using this scroll state before selecting the opening row.
		hasRows := len(f.liveRows()) > 0
		needsMeasurement := hasRows && (len(f.tops) == 0 || (p.Default == LastAnchor && anchor != "" && !anchorMeasured))
		if needsMeasurement && f.initWait < 3 {
			f.initWait++
			pt.AnimationFrame()
			return
		}
		if len(f.tops) > 0 || !hasRows {
			f.applied = true
			switch p.Default {
			case Start:
				s.ScrollTo(0, 0)
				f.wantStick = false
				f.following = false
			case LastAnchor:
				if top, ok := f.tops[anchor]; ok {
					s.ScrollTo(0, max(0, top-f.peek))
					f.wantStick = false
					f.following = false
				} else {
					s.ScrollTo(0, math.MaxFloat32)
				}
			default:
				s.ScrollTo(0, math.MaxFloat32)
			}
			pt.AnimationFrame()
			return
		}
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
	curMax := s.MaxY()
	if p.AutoScroll && f.maxSeen >= 0 && curMax > f.maxSeen+0.5 &&
		(f.atFoot && s.Y() >= f.maxSeen-1 || f.following && s.Scrolling()) {
		f.wantStick = true
	}
	if f.wantStick && curMax != f.maxSeen {
		f.wantStick = false
		f.following = true
		s.ScrollTo(0, math.MaxFloat32, ui.Animation{Duration: 200 * time.Millisecond})
		pt.AnimationFrame()
	}
	f.maxSeen = curMax
}

func jumpButton(tk *theme.Tokens, s *ui.ScrollState, f *feed) {
	bar := ui.Row().Style(style.Position(style.Absolute), style.Left(0), style.Right(0), style.Bottom(16), style.Justify(style.Center))
	bar.Children(func() {
		btn := ui.ButtonBase().Style(
			style.Width(32), style.Height(32), style.Align(style.Center), style.Justify(style.Center),
			style.Radius(999), style.BorderWidth(1),
			style.BorderColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Border })),
			style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Background })),
			style.Shadow(style.BoxShadow{X: 0, Y: 4, Blur: 6, Spread: -1, Color: style.RGBA(0, 0, 0, 0.1)}),
			style.Hover(style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Muted }))),
			style.Cursor(style.CursorPointer),
		).FocusRing(false).Label("Scroll to end")
		btn.Children(func() {
			ui.Icon(arrowDown).Style(
				style.FontSize(16),
				style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })),
			)
		})
		btn.OnClick(func() {
			f.wantStick = true
			s.ScrollTo(0, math.MaxFloat32, ui.Smooth)
		})
	})
}

// Reset forgets a feed's rows, anchors and measurements for s, so a rebuilt
// transcript opens again where Props.Default says, keeping s and the container
// it tracks. Use it when the conversation is replaced rather than reopened.
func Reset(s *ui.ScrollState) {
	f := feeds[s]
	if f == nil {
		return
	}
	f.rows = f.rows[:0]
	f.byID = map[string]*row{}
	f.tops = map[string]float32{}
	f.bots = map[string]float32{}
	f.prevTops = map[string]float32{}
	f.winTops = map[string]float32{}
	f.winBots = map[string]float32{}
	f.lastOrder = f.lastOrder[:0]
	f.lastCount = -1
	f.applied, f.initWait = false, 0
	f.wantStick, f.wantAnchor, f.wantJump = false, "", ""
	f.following, f.atFoot = false, true
	f.maxSeen = -1
	f.passRows = nil
	f.passSeen = nil
}

// Item draws one transcript row and registers it under id, so the scroller
// can anchor, preserve and jump to it. Anchor marks the row that starts a
// turn, as scrollAnchor.
func Item(id string, anchor bool, content func()) ui.Element {
	e := ui.Column().Style(style.Width(style.Fill), style.NoShrink(true))
	e.Children(content)
	f := current
	if f == nil {
		return e
	}
	r := f.byID[id]
	if r != nil {
		// Rebuilt content: point the row at its new element in place.
		r.el, r.anchor = e, anchor
	} else {
		r = &row{id: id, anchor: anchor, el: e}
		f.byID[id] = r
	}
	// Rows come in document order on every build; seeing a row again means a
	// rebuild started from the top, so the new pass replaces the order.
	if f.passSeen == nil {
		f.passSeen = map[string]bool{}
	}
	if f.passSeen[id] {
		f.passRows = f.passRows[:0]
		clear(f.passSeen)
	}
	f.passSeen[id] = true
	f.passRows = append(f.passRows, r)
	f.rows = f.passRows
	// An appended anchor asks for the anchor scroll.
	if f.applied && anchor && len(f.lastOrder) > 0 && !contains(f.lastOrder, id) {
		f.wantAnchor = id
	}
	return e
}

func (f *feed) lastAnchor() string {
	id := ""
	for _, r := range f.liveRows() {
		if r.anchor {
			id = r.id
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
	if _, ok := f.byID[id]; !ok {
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
// at or above the viewport's top, as currentAnchorId. It reads where the
// feed is scrolled, so a binding it runs in follows the reader.
func CurrentAnchor(s *ui.ScrollState) string {
	f := feeds[s]
	if f == nil {
		return ""
	}
	_ = s.Y()
	id, first := "", ""
	for _, r := range f.liveRows() {
		if !r.anchor {
			continue
		}
		if first == "" {
			first = r.id
		}
		if f.winTops[r.id] <= f.vtop+1 {
			id = r.id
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
	for _, r := range f.liveRows() {
		if f.winBots[r.id] > f.vtop && f.winTops[r.id] < f.vtop+f.height {
			out = append(out, r.id)
		}
	}
	return out
}

var arrowDown = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 5v14"/><path d="m19 12-7 7-7-7"/></svg>`))
