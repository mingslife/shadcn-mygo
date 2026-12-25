// Package drawer provides swipeable, edge-attached drawers for MyGo.
package drawer

import (
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/direction"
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
	// Depth, when set, gives the number of open drawers mounted above this one
	// now: drawers created once can report the stack as it changes, over
	// StackDepth.
	Depth func() int

	// SnapPoints apply to vertical drawers. Values in (0, 1] are viewport
	// fractions; values above 1 are DIPs. The drawer opens at the lowest point
	// by default. SnapPoint optionally controls the active value in these units.
	SnapPoints        []float32
	SnapPoint         *ui.Signal[float32]
	OnSnapPointChange func(float32)
}

const duration = 400 * time.Millisecond

var curve = ui.CubicBezier(.22, 1, .36, 1)

var heightTransition = ui.Transition{
	Animation: ui.Animation{Duration: 250 * time.Millisecond, Ease: curve},
	Size:      true,
}

// depth reports how many open drawers sit above this one now.
func (p Props) depth() int {
	if p.Depth != nil {
		return p.Depth()
	}
	return p.StackDepth
}

type point struct {
	value, height float32
}

// Drawer binds its visibility to open. Build header, body and footer inside
// content. Closing actions can clear open; Escape and swipe do so automatically.
func Drawer(open *ui.Signal[bool], p Props, content func()) {
	c := ui.Current()
	rtl := direction.RTL()
	side := p.SwipeDirection
	vertical := side == Down || side == Up
	winSize := c.Size()

	shown := ui.NewSignal(open.Peek())
	snapSig := ui.NewSignal(float32(0))
	dragSig := ui.NewSignal(float32(0))
	swipingSig := ui.NewSignal(false)
	lockedSig := ui.NewSignal(false)
	exitOffsetSig := ui.NewSignal(float32(0))

	progress := ui.AnimateTo(func() float32 {
		if open.Get() {
			return 1
		}
		return 0
	}, ui.Animation{Duration: duration, Ease: curve})

	computeMetrics := func() (width, height, inset, maxHeight float32, points []point, active int) {
		sz := winSize.Get()
		width, height = sz.Width, sz.Height
		if width <= 0 {
			width = 800
		}
		if height <= 0 {
			height = 600
		}
		inset = p.Inset
		if inset <= 0 {
			inset = 8
		}
		inset = min(inset, min(width, height)/4)
		maxHeight = p.MaxHeight
		if maxHeight <= 0 {
			maxHeight = max(height*.5, height-96)
		}
		maxHeight = min(maxHeight, height-2*inset)
		points = snapPoints(p, vertical, height, height-2*inset)
		if len(points) > 0 {
			want := snapSig.Get()
			if p.SnapPoint != nil {
				want = p.SnapPoint.Get()
			}
			for i, pt := range points {
				if pt.value == want {
					active = i
					break
				}
			}
		}
		return
	}

	ui.Watch(open.Get, func(isOpen, _ bool) {
		if isOpen {
			if !shown.Peek() {
				_, _, _, _, points, _ := computeMetrics()
				if len(points) > 0 && snapSig.Peek() == 0 {
					snapSig.Set(points[0].value)
				}
			}
			shown.Set(true)
			exitOffsetSig.Set(0)
		} else {
			swipingSig.Set(false)
			lockedSig.Set(false)
			dragSig.Set(0)
		}
	})

	ui.Watch(func() bool { return !open.Get() && progress.Get() <= 0.001 }, func(done, _ bool) {
		if done && shown.Peek() {
			shown.Set(false)
			exitOffsetSig.Set(0)
		}
	})

	setSnap := func(value float32) {
		snapSig.Set(value)
		if p.SnapPoint != nil {
			p.SnapPoint.Set(value)
		}
		if p.OnSnapPointChange != nil {
			p.OnSnapPointChange(value)
		}
	}

	ui.Show(shown, func() {
		tk := theme.TokensOf()
		ui.Overlay(func() {
			layer := ui.Box().Style(
				style.Position(style.Absolute),
				style.Left(0),
				style.Right(0),
				style.Top(0),
				style.Bottom(0),
			)
			if rtl {
				layer.Direction(ui.RightToLeft)
			}
			if p.NonModal {
				layer.PassThrough(true)
			} else {
				layer.Modal()
			}

			var panel ui.Element
			currentExtent := func() float32 {
				width, _, inset, maxHeight, points, active := computeMetrics()
				if len(points) > 0 {
					return points[active].height
				}
				if vertical {
					if panel.Valid() {
						if h := panel.Bounds().H; h > 0 {
							return h
						}
					}
					if p.Height > 0 {
						return min(p.Height, maxHeight)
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
				return min(size, width-2*inset)
			}

			if !p.NonModal {
				ui.Effect(func() {
					_ = progress.Get()
					_ = lockedSig.Get()
					_ = dragSig.Get()
					_ = exitOffsetSig.Get()
					_ = p.depth()
					layer.Repaint()
				})
				layer.Draw(func(pt *ui.Painter, r ui.Rect) {
					if p.depth() > 0 {
						return
					}
					prog := progress.Peek()
					_, _, _, _, points, _ := computeMetrics()
					extent := currentExtent()
					offset := float32(0)
					if lockedSig.Peek() {
						offset = dragSig.Peek()
					}
					if len(points) > 0 {
						offset = max(0, offset-(extent-points[0].height))
					} else {
						offset = max(0, offset)
					}
					offset += exitOffsetSig.Peek() * prog
					minDim := max(0, min(1, p.OverlayMinOpacity))
					if len(points) > 0 && p.OverlayMinOpacity == 0 {
						minDim = .5
					}
					dim := prog * max(minDim, 1-max(0, offset)/max(1, extent))
					frost.Paint(pt, r, 8*dim, .30*dim)
				})
			}

			layer.OverlayShortcut(0, ui.KeyEscape, func() {
				if p.depth() > 0 {
					return
				}
				if open.Peek() {
					open.Set(false)
				}
			})

			layer.Children(func() {
				// cn-drawer-popup: bg-popover, rounded-[min(radius-4xl, 24)], border
				// border-popover (dark:border-border), shadow-xl.
				attrs := []style.Attr{
					style.Position(style.Absolute),
					style.Radius(min(24, tk.Radius+16)),
					style.Overflow(style.Clip),
					style.MinHeight(0),
					style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Popover })),
					style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })),
					style.FontSize(14),
					style.BorderWidth(1),
					style.BorderColor(theme.Adaptive(func(t *theme.Tokens) style.Color {
						if t.Dark {
							return t.Border
						}
						return t.Popover
					})),
					style.Shadow(
						style.BoxShadow{Y: 20, Blur: 25, Spread: -5, Color: style.RGBA(0, 0, 0, .1)},
						style.BoxShadow{Y: 8, Blur: 10, Spread: -6, Color: style.RGBA(0, 0, 0, .1)},
					),
					style.Dynamic(func() style.Attr {
						width, height, inset, maxHeight, points, _ := computeMetrics()
						prog := progress.Get()
						var list []style.Attr
						if vertical {
							list = append(list, style.Left(inset), style.Right(inset), style.MaxHeight(maxHeight))
							if p.Height > 0 && len(points) == 0 {
								list = append(list, style.Height(p.Height))
							}
							if side == Up {
								list = append(list, style.Top(inset))
							} else {
								list = append(list, style.Bottom(inset))
							}
						} else {
							size := p.Width
							if size <= 0 {
								size = width * .75
								if width >= 640 {
									size = 384
								}
							}
							size = min(size, width-2*inset)
							list = append(list, style.Top(inset), style.Bottom(inset), style.Width(size))
							if side == Left {
								list = append(list, style.Left(inset))
							} else {
								list = append(list, style.Right(inset))
							}
						}

						extent := currentExtent()
						offset := float32(0)
						if lockedSig.Get() {
							offset = dragSig.Get()
						}
						if len(points) > 0 {
							h := min(points[len(points)-1].height, extent-offset)
							list = append(list,
								style.Height(max(points[0].height, h)),
								style.MaxHeight(height-2*inset),
							)
							offset = max(0, offset-(extent-points[0].height))
							if !swipingSig.Get() {
								list = append(list, ui.Animate(&heightTransition))
							}
						} else {
							offset = max(0, offset)
						}
						offset += exitOffsetSig.Get() * prog
						if d := p.depth(); d > 0 {
							sc := max(.75, 1-.05*float32(d))
							originX, originY := along(side, -.5)
							list = append(list, style.Scale(sc), style.Origin(.5+originX, .5+originY))
							offset -= 16 * float32(d)
						}
						x, y := along(side, offset+(1-prog)*(extent+inset+2))
						list = append(list, style.X(-x), style.Y(-y))
						return style.Of(list...)
					}),
				}
				if p.ShowSwipeHandle {
					switch side {
					case Down:
						attrs = append(attrs, style.Padding(12, 0, 0, 0))
					case Up:
						attrs = append(attrs, style.Padding(0, 0, 12, 0))
					case Left:
						// The handle strip is at the trailing edge.
						attrs = append(attrs, style.Padding(0, 12, 0, 0))
					case Right:
						attrs = append(attrs, style.Padding(0, 0, 0, 12))
					}
				}
				panel = ui.Column().Style(attrs...).Role(ui.RoleDialog).Label(p.Title)
				if !p.DisablePointerDismissal {
					panel.OnPressOutside(func() {
						if p.depth() > 0 {
							return
						}
						if open.Peek() {
							open.Set(false)
						}
					})
				}

				var handle ui.Element
				panel.Children(func() {
					// Vertical drawers center their header text, as the docs'
					// group-data-[swipe-axis=y]/drawer-popup:text-center.
					wasVertical := drawerVertical
					drawerVertical = vertical
					content()
					drawerVertical = wasVertical
					handle = swipeHandle(p, vertical)
				})

				if p.StackDepth == 0 {
					var dragging bool
					var startWin ui.Point
					var lastWin ui.Point
					var lastTime time.Time
					var vx, vy float32
					ax, ay := along(side, -1)

					onPtr := func(ev ui.PointerEvent) {
						if !open.Peek() {
							return
						}
						switch ev.Kind {
						case ui.PointerPress:
							if ev.Button != 0 {
								return
							}
							dragging = true
							startWin = ev.Window
							lastWin = ev.Window
							lastTime = time.Now()
							vx, vy = 0, 0
							swipingSig.Set(true)
							lockedSig.Set(false)
							dragSig.Set(0)
						case ui.PointerMove:
							if !dragging {
								return
							}
							now := time.Now()
							if dt := float32(now.Sub(lastTime).Seconds()); dt > 0.001 {
								vx = (ev.Window.X - lastWin.X) / dt
								vy = (ev.Window.Y - lastWin.Y) / dt
							}
							lastWin = ev.Window
							lastTime = now
							dx := ev.Window.X - startWin.X
							dy := ev.Window.Y - startWin.Y
							drag := ax*dx + ay*dy
							cross := ay*dx + ax*dy
							dragSig.Set(drag)
							if !lockedSig.Peek() && abs(drag) >= 5 && abs(drag) > abs(cross) {
								lockedSig.Set(true)
							}
						case ui.PointerRelease:
							if !dragging {
								return
							}
							dragging = false
							if lockedSig.Peek() {
								_, _, _, _, points, active := computeMetrics()
								extent := currentExtent()
								drag := dragSig.Peek()
								projected := drag + max(-180, min(180, (ax*vx+ay*vy)*.12))
								if len(points) == 0 {
									if projected > min(110, max(40, extent*.28)) {
										exitOffsetSig.Set(max(0, drag))
										open.Set(false)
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
										exitOffsetSig.Set(max(0, drag))
										open.Set(false)
									} else if best != active {
										setSnap(points[best].value)
									}
								}
							}
							swipingSig.Set(false)
							lockedSig.Set(false)
							dragSig.Set(0)
						case ui.PointerCancel:
							dragging = false
							swipingSig.Set(false)
							lockedSig.Set(false)
							dragSig.Set(0)
						}
					}

					panel.OnPointer(onPtr)
					if handle.Valid() {
						handle.OnPointer(onPtr)
						if len(p.SnapPoints) > 1 {
							handle.Role(ui.RoleButton).Label("Resize drawer").Focusable()
							larger, smaller := ui.KeyUp, ui.KeyDown
							if side == Up {
								larger, smaller = smaller, larger
							}
							handle.OnShortcut(0, larger, func() {
								_, _, _, _, points, active := computeMetrics()
								if active < len(points)-1 {
									setSnap(points[active+1].value)
								}
							})
							handle.OnShortcut(0, smaller, func() {
								_, _, _, _, points, active := computeMetrics()
								if active > 0 {
									setSnap(points[active-1].value)
								}
							})
						}
					}
				}
			})
		})
	})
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

func swipeHandle(p Props, vertical bool) ui.Element {
	// cn-drawer-swipe-handle: a 12-DIP strip (h-3 or w-3) holding the 100×6 bar,
	// centered along the strip and at its content-facing edge: items-end for
	// down, items-start for up, justify-start for left and justify-end for
	// right. The strip is a column, so Align runs across it and Justify along.
	attrs := []style.Attr{
		style.Position(style.Absolute),
		style.NoShrink(true),
		style.Cursor(style.CursorGrab),
	}
	switch p.SwipeDirection {
	case Up:
		attrs = append(attrs, style.Bottom(0), style.Left(0), style.Right(0), style.Height(12), style.Align(style.Center), style.Justify(style.Start))
	case Left:
		attrs = append(attrs, style.Right(0), style.Top(0), style.Bottom(0), style.Width(12), style.Align(style.Start), style.Justify(style.Center))
	case Right:
		attrs = append(attrs, style.Left(0), style.Top(0), style.Bottom(0), style.Width(12), style.Align(style.End), style.Justify(style.Center))
	default:
		attrs = append(attrs, style.Top(0), style.Left(0), style.Right(0), style.Height(12), style.Align(style.Center), style.Justify(style.End))
	}
	e := ui.Box().Style(attrs...)
	if p.ShowSwipeHandle && p.StackDepth == 0 {
		e.Children(func() {
			barAttrs := []style.Attr{
				style.Radius(999),
				style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Muted })),
			}
			if vertical {
				barAttrs = append(barAttrs, style.Width(100), style.Height(6))
			} else {
				barAttrs = append(barAttrs, style.Width(6), style.Height(100))
			}
			ui.Box().Style(barAttrs...)
		})
	}
	return e
}

func abs(v float32) float32 { return max(v, -v) }

// drawerVertical reports the axis of the drawer whose content is being built,
// so Header can center vertical drawers' titles as the docs do.
var drawerVertical bool

// Header builds the title and description block: gap 6, p-4 pb-0 (md:gap-1.5),
// centered on vertical drawers and left-aligned on side drawers.
func Header(title, description string) ui.Element {
	var center []style.Attr
	if drawerVertical {
		center = append(center, style.TextAlign(style.Center))
	}
	return ui.Column().Style(style.NoShrink(true), style.Gap(6), style.Padding(16, 16, 0, 16)).Children(func() {
		ui.Text(title).Style(append([]style.Attr{style.FontSize(16), style.FontWeight(500), style.LineHeight(1.5)}, center...)...)
		if description != "" {
			ui.Text(description).Style(append([]style.Attr{
				style.FontSize(14),
				style.FixedLineHeight(20),
				style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })),
			}, center...)...)
		}
	})
}

// Footer keeps actions at the bottom, outside the body scroll area.
func Footer(actions func()) ui.Element {
	return ui.Column().Style(style.NoShrink(true), style.Gap(8), style.Padding(0, 16, 16, 16)).Children(actions)
}
