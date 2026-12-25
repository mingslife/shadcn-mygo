package switchui

import (
	"fmt"
	"image/color"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func closeColor(t *testing.T, got color.RGBA, want s.Color, tolerance int) {
	t.Helper()
	for i, pair := range [][2]uint8{{got.R, want.R}, {got.G, want.G}, {got.B, want.B}} {
		if d := int(pair[0]) - int(pair[1]); d < -tolerance || d > tolerance {
			t.Fatalf("channel %d: pixel %v, want %v (tolerance %d)", i, got, want, tolerance)
		}
	}
}

func TestNovaGeometryAndColors(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, size := range []Size{Default, Small} {
			for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
				for _, checked := range []bool{false, true} {
					t.Run(fmt.Sprintf("dark=%v/size=%d/rtl=%v/checked=%v", dark, size, dir == ui.RightToLeft, checked), func(t *testing.T) {
						tokens := theme.Light()
						if dark {
							tokens = theme.Dark()
						}
						// Distinct colors also reveal whether dark input/80 is
						// composited over the actual parent, not the page token.
						tokens.Input = s.RGB(60, 120, 180)
						tokens.Primary = s.RGB(190, 60, 40)
						tokens.Background = s.RGB(250, 240, 230)
						tokens.Foreground = s.RGB(20, 200, 80)
						tokens.PrimaryForeground = s.RGB(220, 200, 20)
						parent := s.RGB(35, 40, 45)
						on := ui.NewSignal(checked)
						tt := ui.NewTester(func() {
							theme.Apply()
							theme.WithTokens(tokens, func() {
								ui.Column().Direction(dir).Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Background(parent)).Children(func() {
									Switch(on, Props{Size: size, Title: "Switch"})
								})
							})
						}, 160, 100)
						tt.SetScale(4)
						tt.Advance(time.Second)
						info, ok := tt.AccessByRole(ui.RoleSwitch, "Switch")
						if !ok || info.Checked != checked {
							t.Fatalf("accessibility state = %+v, found %v", info, ok)
						}
						w, h, diameter := float32(32), float32(18.4), float32(16)
						if size == Small {
							w, h, diameter = 24, 14, 12
						}
						b := info.Bounds
						if math.Abs(float64(b.W-w)) > 0.01 || math.Abs(float64(b.H-h)) > 0.01 {
							t.Fatalf("track size = %v x %v, want %v x %v", b.W, b.H, w, h)
						}
						img := tt.Image()
						scale := float32(img.Bounds().Dx()) / 160
						thumb := tokens.Background
						if dark && checked {
							thumb = tokens.PrimaryForeground
						} else if dark {
							thumb = tokens.Foreground
						}
						bg := tokens.Input
						if dark {
							bg = theme.Over(parent, bg.Alpha(0.8))
						}
						if checked {
							bg = tokens.Primary
						}
						thumbLeft := checked == (dir == ui.RightToLeft)
						tx, bx := b.X+1+diameter/2, b.X+b.W-3
						if !thumbLeft {
							tx, bx = b.X+b.W-1-diameter/2, b.X+3
						}
						pixel := func(x, y float32) color.RGBA {
							return img.RGBAAt(int(x*scale), int(y*scale))
						}
						closeColor(t, pixel(tx, b.Y+b.H/2), thumb, 3)
						closeColor(t, pixel(bx, b.Y+b.H/2), bg, 3)
						// The horizontal diameter starts 1px inside the track
						// on the occupied side, with a 14px/10px translation.
						first, last := -1, -1
						for x := int(b.X * scale); x < int((b.X+b.W)*scale); x++ {
							p := img.RGBAAt(x, int((b.Y+b.H/2)*scale))
							if abs(int(p.R)-int(thumb.R)) <= 3 && abs(int(p.G)-int(thumb.G)) <= 3 && abs(int(p.B)-int(thumb.B)) <= 3 {
								if first < 0 {
									first = x
								}
								last = x
							}
						}
						if first < 0 {
							t.Fatal("thumb not rendered")
						}
						left := float32(first)/scale - b.X
						right := b.X + b.W - float32(last+1)/scale
						near := left
						if !thumbLeft {
							near = right
						}
						if math.Abs(float64(near-1)) > 0.6 || math.Abs(float64(float32(last-first+1)/scale-diameter)) > 0.6 {
							t.Fatalf("thumb bounds: left inset %v, right inset %v, width %v; want edge inset 1 and width %v", left, right, float32(last-first+1)/scale, diameter)
						}
					})
				}
			}
		}
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func TestNovaKeyboardAndAccessibility(t *testing.T) {
	for _, disabled := range []bool{false, true} {
		for _, initial := range []bool{false, true} {
			t.Run(fmt.Sprintf("disabled=%v/checked=%v", disabled, initial), func(t *testing.T) {
				on := ui.NewSignal(initial)
				tt := ui.NewTester(func() {
					theme.Apply()
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						Switch(on, Props{Title: "Switch", Disabled: disabled, Invalid: true})
					})
				}, 160, 100)
				info, ok := tt.AccessByRole(ui.RoleSwitch, "Switch")
				if !ok || !info.Invalid || info.Disabled != disabled || info.Checked != initial {
					t.Fatalf("accessibility state = %+v, found %v", info, ok)
				}
				tt.Key(0, ui.KeyTab)
				info, _ = tt.AccessByRole(ui.RoleSwitch, "Switch")
				if info.Focused == disabled {
					t.Fatalf("focused = %v, disabled = %v", info.Focused, disabled)
				}
				tt.Key(0, ui.KeySpace)
				if on.Peek() != (initial != !disabled) {
					t.Fatalf("after Space = %v, initial = %v, disabled = %v", on, initial, disabled)
				}
				info, _ = tt.AccessByRole(ui.RoleSwitch, "Switch")
				if info.Checked != on.Peek() {
					t.Fatalf("accessible checked = %v, value = %v", info.Checked, on)
				}
				tt.Press(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2}, 0)
				tt.Release(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
				if on.Peek() != initial {
					t.Fatalf("after pointer activation = %v, want %v", on, initial)
				}
				if !disabled {
					tt.Key(0, ui.KeyTab)
					tt.Key(0, ui.KeyEnter)
					if on.Peek() == initial {
						t.Fatal("Enter did not activate focused switch")
					}
				}
			})
		}
	}
}

func TestNovaThumbAnimation(t *testing.T) {
	on := ui.NewSignal(false)
	tokens := theme.Light()
	tokens.Background = s.RGB(250, 240, 230)
	tokens.Input = s.RGB(30, 60, 90)
	tokens.Primary = s.RGB(80, 120, 160)
	tt := ui.NewTester(func() {
		theme.Apply()
		theme.WithTokens(tokens, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Background(s.RGB(0, 0, 0))).Children(func() {
				Switch(on, Props{Title: "Switch"})
			})
		})
	}, 160, 100)
	tt.SetScale(4)
	info, _ := tt.AccessByRole(ui.RoleSwitch, "Switch")
	b := info.Bounds
	thumbLeft := func() float32 {
		img := tt.Image()
		scale := float32(img.Bounds().Dx()) / 160
		for x := int(b.X * scale); x < int((b.X+b.W)*scale); x++ {
			p := img.RGBAAt(x, int((b.Y+b.H/2)*scale))
			if abs(int(p.R)-int(tokens.Background.R)) < 4 && abs(int(p.G)-int(tokens.Background.G)) < 4 && abs(int(p.B)-int(tokens.Background.B)) < 4 {
				return float32(x)/scale - b.X
			}
		}
		t.Fatal("thumb not rendered")
		return 0
	}
	start := thumbLeft()
	tt.Press(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}, 0)
	tt.Release(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Advance(75 * time.Millisecond)
	middle := thumbLeft()
	tt.Advance(100 * time.Millisecond)
	end := thumbLeft()
	if middle <= start+0.5 || middle >= end-0.5 || math.Abs(float64(end-start-14)) > 0.6 {
		t.Fatalf("thumb animation: start=%v middle=%v end=%v; want intermediate motion and 14px travel", start, middle, end)
	}
}

func TestNovaFocusInvalidAndDisabledPaint(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, state := range []string{"focus", "invalid", "invalid-focus", "disabled"} {
			t.Run(fmt.Sprintf("dark=%v/%s", dark, state), func(t *testing.T) {
				tokens := theme.Light()
				if dark {
					tokens = theme.Dark()
				}
				parent := s.RGB(230, 230, 230)
				tokens.Primary = s.RGB(40, 80, 120)
				tokens.Ring = s.RGB(30, 180, 90)
				tokens.Destructive = s.RGB(210, 40, 70)
				on := ui.NewSignal(true)
				props := Props{Title: "Switch", Disabled: state == "disabled", Invalid: state == "invalid" || state == "invalid-focus"}
				tt := ui.NewTester(func() {
					theme.Apply()
					theme.WithTokens(tokens, func() {
						ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Background(parent)).Children(func() {
							Switch(on, props)
						})
					})
				}, 160, 100)
				tt.SetScale(4)
				if state == "focus" || state == "invalid-focus" {
					tt.Key(0, ui.KeyTab)
					tt.Advance(time.Second)
				}
				info, _ := tt.AccessByRole(ui.RoleSwitch, "Switch")
				b := info.Bounds
				img := tt.Image()
				scale := float32(img.Bounds().Dx()) / 160
				pixel := func(x, y float32) color.RGBA {
					return img.RGBAAt(int(x*scale), int(y*scale))
				}
				if state == "disabled" {
					closeColor(t, pixel(b.X+3, b.Y+b.H/2), theme.Over(parent, tokens.Primary.Alpha(0.5)), 4)
					return
				}
				border, ring := tokens.Ring, tokens.Ring.Alpha(0.5)
				if props.Invalid {
					border, ring = tokens.Destructive, tokens.Destructive.Alpha(0.2)
					if dark {
						border, ring = tokens.Destructive.Alpha(0.5), tokens.Destructive.Alpha(0.4)
					}
				}
				closeColor(t, pixel(b.X+0.5, b.Y+b.H/2), theme.Over(tokens.Primary, border), 8)
				closeColor(t, pixel(b.X-1.5, b.Y+b.H/2), theme.Over(parent, ring), 8)
			})
		}
	}
}
