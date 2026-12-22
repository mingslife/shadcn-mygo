// Package drawer provides swipeable, edge-attached drawers for MyGo.
package drawer

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/internal/frost"
	"github.com/mingslife/shadcn-mygo/theme"
)

// SwipeDirection is the physical direction in which the drawer closes.
type SwipeDirection uint8

const (
	Down SwipeDirection = iota
	Up
	Left
	Right
)

type Props struct {
	Title                   string
	SwipeDirection          SwipeDirection
	ShowSwipeHandle         bool
	NonModal                bool
	DisablePointerDismissal bool

	// Width applies to side drawers. Height and MaxHeight apply to vertical ones.
	// Zero uses the defaults: 75% width (384 DIPs on wide windows) and a
	// content-sized height capped 96 DIPs short of the viewport.
	Width, Height, MaxHeight float32
	// Inset floats the drawer in from the window. Zero uses 8 DIPs.
	Inset float32
	// OverlayMinOpacity is the minimum multiplier during a swipe. Zero
	// uses 0.5 with snap points and 0 without them.
	OverlayMinOpacity float32
	// StackDepth is the number of open drawers mounted above this one.
	StackDepth int

	// SnapPoints apply to vertical drawers. Values in (0, 1] are viewport
	// fractions; values above 1 are DIPs. The drawer opens at the lowest point
	// by default. SnapPoint optionally controls the active value in these units.
	SnapPoints        []float32
	SnapPoint         *float32
	OnSnapPointChange func(float32)
}

const duration = 400 * time.Millisecond

var curve = ui.CubicBezier(.22, 1, .36, 1)

type animationKey uint8

const (
	enter animationKey = iota
	exit
)

type state struct {
	shown         bool
	snap, drag    float32
	swipe, locked bool
	cross         float32
	exitOffset    float32
}

type point struct {
	value, height float32
}

// Drawer binds its visibility to open. Build header, body and footer inside
// content. Closing actions can clear open; Escape and swipe do so automatically.
func Drawer(c *ui.Context, open *bool, p Props, content func()) ui.Element {
	anchor := ui.Box(c).Absolute().Size(0, 0).PassThrough()
	s := ui.Local(anchor, "drawer", func() state { return state{} })
	opening := *open && !s.shown
	if !*open && !s.shown {
		return ui.Element{}
	}
	s.shown = true
	width, height := c.Size()
	tk := theme.TokensOf(c)
	side := p.SwipeDirection
	vertical := side == Down || side == Up
	inset := p.Inset
	if inset <= 0 {
		inset = 8
	}
	inset = min(inset, min(width, height)/4)
	maxHeight := p.MaxHeight
	if maxHeight <= 0 {
		maxHeight = max(height*.5, height-96)
	}
	maxHeight = min(maxHeight, height-2*inset)
	points := snapPoints(p, vertical, height, height-2*inset)
	active := 0
	if len(points) > 0 {
		if opening {
			s.snap = points[0].value
		}
		want := s.snap
		if p.SnapPoint != nil {
			want = *p.SnapPoint
		}
		for i, pt := range points {
			if pt.value == want {
				active = i
				break
			}
		}
	}
	if !*open {
		s.swipe, s.locked, s.drag, s.cross = false, false, 0, 0
	} else {
		s.exitOffset = 0
	}

	var panel ui.Element
	ui.Overlay(c, func() {
		layer := ui.Box(c).Key(open).Absolute().Left(0).Right(0).Top(0).Bottom(0)
		if p.NonModal {
			layer.PassThrough()
		} else {
			layer.Modal()
		}
		key, from, to := enter, float32(0), float32(1)
		if !*open {
			key, from, to = exit, 1, 0
		}
		progress := layer.Keyframes(key, []ui.Keyframe{{At: 0, Value: from}, {At: duration, Value: to, Ease: curve}}, ui.KeyframeOptions{})
		if key == exit && progress <= .001 {
			*s = state{}
			c.Invalidate()
			return
		}
		var dim float32
		if !p.NonModal && p.StackDepth == 0 {
			layer.Draw(func(pt *ui.Painter, r ui.Rect) {
				frost.Paint(pt, r, 8*dim, .30*dim)
			})
		}

		layer.Children(func() {
			panel = ui.Column(c).Absolute().Role(ui.RoleDialog).Label(p.Title).
				Radius(min(24, tk.Radius+12)).Clip().MinHeight(0).
				Background(tk.Popover).TextColor(tk.Foreground).FontSize(14).
				Border(1, tk.Border).Shadow(0, 10, 25, -5, ui.RGBA(0, 0, 0, .18))
			if p.ShowSwipeHandle {
				switch side {
				case Down:
					panel.Padding(12, 0, 0, 0)
				case Up:
					panel.Padding(0, 0, 12, 0)
				}
			}
			if *open && !opening && p.StackDepth == 0 &&
				(layer.OverlayShortcut(0, ui.KeyEscape) || !p.DisablePointerDismissal && panel.PressedOutside()) {
				*open = false
				c.Invalidate()
			}

			extent := position(panel, p, width, inset, maxHeight, vertical)
			if vertical {
				extent = panel.Bounds().H
				if extent <= 0 {
					extent = maxHeight
				}
			}
			if len(points) > 0 {
				extent = points[active].height
			}
			var handle ui.Element
			panel.Children(func() {
				content()
				handle = swipeHandle(c, p, tk, vertical)
			})
			if *open && p.StackDepth == 0 {
				swiping(c, panel, handle, open, s, p, points, active, extent)
			}

			offset := float32(0)
			if s.locked {
				offset = s.drag
			}
			if len(points) > 0 {
				h := min(points[len(points)-1].height, extent-offset)
				panel.Height(max(points[0].height, h)).MaxHeight(height - 2*inset)
				offset = max(0, offset-(extent-points[0].height))
				if !s.swipe {
					panel.Transition(ui.ElementTransition{Height: true, Duration: 250 * time.Millisecond, Ease: curve})
				}
			} else {
				offset = max(0, offset)
			}
			offset += s.exitOffset * progress
			minDim := max(0, min(1, p.OverlayMinOpacity))
			if len(points) > 0 && p.OverlayMinOpacity == 0 {
				minDim = .5
			}
			dim = progress * max(minDim, 1-max(0, offset)/max(1, extent))
			if p.StackDepth > 0 {
				scale := max(.75, 1-.05*float32(p.StackDepth))
				panel.Scale(scale, scale)
				offset -= 16 * float32(p.StackDepth)
				originX, originY := along(side, -.5)
				panel.TransformOrigin(.5+originX, .5+originY)
			}
			x, y := along(side, offset+(1-progress)*(extent+inset+2))
			// along points inward, so negate to move with the swipe.
			panel.Translate(-x, -y)
		})
	})
	return panel
}

func position(panel ui.Element, p Props, width, inset, maxHeight float32, vertical bool) float32 {
	if vertical {
		panel.Left(inset).Right(inset).MaxHeight(maxHeight)
		if p.Height > 0 {
			panel.Height(p.Height)
		}
		if p.SwipeDirection == Up {
			panel.Top(inset)
		} else {
			panel.Bottom(inset)
		}
		return maxHeight
	}
	size := p.Width
	if size <= 0 {
		size = width * .75
		if width >= 640 {
			size = 384
		}
	}
	size = min(size, width-2*inset)
	panel.Top(inset).Bottom(inset).Width(size)
	if p.SwipeDirection == Left {
		panel.Left(inset)
	} else {
		panel.Right(inset)
	}
	return size
}

func snapPoints(p Props, vertical bool, viewport, capHeight float32) []point {
	if !vertical {
		return nil
	}
	if p.MaxHeight > 0 {
		capHeight = min(capHeight, p.MaxHeight)
	}
	var points []point
	for _, v := range p.SnapPoints {
		if !(v > 0) {
			continue
		}
		h := v
		if v <= 1 {
			h = v * viewport
		}
		points = append(points, point{v, min(h, capHeight)})
	}
	slices.SortStableFunc(points, func(a, b point) int {
		if a.height < b.height {
			return -1
		}
		if a.height > b.height {
			return 1
		}
		return 0
	})
	return slices.CompactFunc(points, func(a, b point) bool { return a.height == b.height })
}

// along is the inward displacement for the edge.
func along(side SwipeDirection, distance float32) (x, y float32) {
	switch side {
	case Up:
		return 0, distance
	case Left:
		return distance, 0
	case Right:
		return -distance, 0
	default:
		return 0, -distance
	}
}

func swipeHandle(c *ui.Context, p Props, tk *theme.Tokens, vertical bool) ui.Element {
	e := ui.Box(c).Shrink(0).Center().Cursor(ui.CursorGrab)
	switch p.SwipeDirection {
	case Up:
		e.Absolute().Bottom(0).Left(0).Right(0).Height(12)
	case Left:
		e.Absolute().Right(0).Top(0).Bottom(0).Width(12)
	case Right:
		e.Absolute().Left(0).Top(0).Bottom(0).Width(12)
	default:
		e.Absolute().Top(0).Left(0).Right(0).Height(12)
	}
	if p.ShowSwipeHandle && p.StackDepth == 0 {
		e.Children(func() {
			bar := ui.Box(c).Radius(999).Background(tk.Muted)
			if vertical {
				bar.Size(100, 6)
			} else {
				bar.Size(6, 100)
			}
		})
	}
	return e
}

func swiping(c *ui.Context, panel, grip ui.Element, open *bool, s *state, p Props, points []point, active int, extent float32) {
	// The panel catches gestures on its free surface. A button or input
	// inside it still takes its own press, and scroll regions can scroll.
	px, py, panelHeld := panel.Dragged()
	pvx, pvy, panelEnded := panel.DragEnded()
	dx, dy, held := grip.Dragged()
	vx, vy, ended := grip.DragEnded()
	if panelHeld {
		dx, dy, held = px, py, true
	}
	if panelEnded {
		vx, vy, ended = pvx, pvy, true
	}
	cancelled := grip.PressCanceled() || panel.PressCanceled()
	ax, ay := along(p.SwipeDirection, -1)
	if held {
		s.swipe = true
		s.drag += ax*dx + ay*dy
		s.cross += ay*dx + ax*dy
		if !s.locked && abs(s.drag) >= 5 && abs(s.drag) > abs(s.cross) {
			s.locked = true
		}
	}
	if len(points) > 1 {
		// The handle is also usable without a pointer.
		grip.Role(ui.RoleButton).Label("Resize drawer").Focusable()
		larger, smaller := ui.KeyUp, ui.KeyDown
		if p.SwipeDirection == Up {
			larger, smaller = smaller, larger
		}
		if grip.Focused() && active < len(points)-1 && grip.Shortcut(0, larger) {
			setSnap(c, s, p, points[active+1].value)
		}
		if grip.Focused() && active > 0 && grip.Shortcut(0, smaller) {
			setSnap(c, s, p, points[active-1].value)
		}
	}
	if ended && s.locked {
		projected := s.drag + max(-180, min(180, (ax*vx+ay*vy)*.12))
		if len(points) == 0 {
			if projected > min(110, max(40, extent*.28)) {
				*open = false
				s.exitOffset = max(0, s.drag)
			}
		} else {
			target := extent - projected
			best := active
			for i, pt := range points {
				if abs(pt.height-target) < abs(points[best].height-target) {
					best = i
				}
			}
			if active == 0 && projected > min(110, max(40, extent*.28)) {
				*open = false
				s.exitOffset = max(0, s.drag)
			} else if best != active {
				setSnap(c, s, p, points[best].value)
			}
		}
		c.Invalidate()
	}
	if ended || cancelled || !held {
		if s.swipe {
			c.Invalidate()
		}
		s.drag, s.cross, s.swipe, s.locked = 0, 0, false, false
	}
}

func setSnap(c *ui.Context, s *state, p Props, value float32) {
	s.snap = value
	if p.SnapPoint != nil {
		*p.SnapPoint = value
	}
	if p.OnSnapPointChange != nil {
		p.OnSnapPointChange(value)
	}
	c.Invalidate()
}

func abs(v float32) float32 { return max(v, -v) }

// Header builds the title and description block.
func Header(c *ui.Context, title, description string) ui.Element {
	tk := theme.TokensOf(c)
	return ui.Column(c).Shrink(0).Gap(4).Padding(16, 16, 0, 16).Children(func() {
		ui.Text(c, title).FontSize(16).FontWeight(500)
		if description != "" {
			ui.Text(c, description).FontSize(14).TextColor(tk.MutedForeground)
		}
	})
}

// Footer keeps actions at the bottom, outside the body scroll area.
func Footer(c *ui.Context, actions func()) ui.Element {
	return ui.Column(c).Shrink(0).Gap(8).Padding(0, 16, 16, 16).Children(actions)
}
