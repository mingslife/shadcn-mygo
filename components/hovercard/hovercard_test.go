package hovercard

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func newHarness(t *testing.T) (*ui.Tester, *ui.Signal[bool]) {
	t.Helper()
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		tk := theme.TokensOf()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(40)).Children(func() {
			trigger := ui.Box().Style(s.Width(80), s.Height(24), s.Background(tk.Border)).Label("trigger")
			Card(trigger, open, Props{}, func() {
				ui.Text("Creates beauty in code.").Style(s.FontSize(14))
			})
		})
	}, 400, 300)
	return tt, open
}

func TestTriggerDelayAndCancellation(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(40)).Children(func() {
			trigger := ui.Box().Style(s.Width(80), s.Height(24))
			Card(trigger, open, Props{Delay: 100 * time.Millisecond}, func() { ui.Text("Content") })
		})
	}, 400, 300)
	tt.MoveTo(ui.Point{X: 60, Y: 50})
	tt.Advance(50 * time.Millisecond)
	if open.Peek() {
		t.Fatal("opened before the trigger delay")
	}
	tt.MoveTo(ui.Point{X: 300, Y: 260})
	tt.Advance(100 * time.Millisecond)
	if open.Peek() {
		t.Fatal("opened after leaving the trigger")
	}
	tt.MoveTo(ui.Point{X: 60, Y: 50})
	tt.Advance(50 * time.Millisecond)
	if open.Peek() {
		t.Fatal("re-entry reused the previous delay")
	}
	tt.Advance(60 * time.Millisecond)
	if !open.Peek() {
		t.Fatal("did not open after the trigger delay")
	}
}

func TestPlacement(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, side := range []Side{SideBottom, SideTop, SideLeft, SideRight, SideInlineStart, SideInlineEnd} {
			t.Run(fmt.Sprintf("direction=%d/side=%d", direction, side), func(t *testing.T) {
				open := ui.NewSignal(true)
				tt := ui.NewTester(func() {
					theme.Apply()
					ui.Column().Direction(direction).Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						trigger := ui.ButtonBase().Style(s.Width(80), s.Height(32)).Label("trigger")
						Card(trigger, open, Props{Side: side, Width: 160}, func() {
							ui.Text("Card")
						})
					})
				}, 800, 600)
				trigger, ok := tt.AccessByRole(ui.RoleButton, "trigger")
				if !ok {
					t.Fatal("trigger not found")
				}
				panel, ok := tt.AccessByRole(ui.RolePopup, "")
				if !ok {
					t.Fatal("panel not found")
				}
				a, b := trigger.Bounds, panel.Bounds
				want := side
				if side == SideInlineStart {
					want = SideLeft
					if direction == ui.RightToLeft {
						want = SideRight
					}
				}
				if side == SideInlineEnd {
					want = SideRight
					if direction == ui.RightToLeft {
						want = SideLeft
					}
				}
				valid := want == SideTop && b.Y+b.H <= a.Y ||
					want == SideBottom && b.Y >= a.Y+a.H ||
					want == SideLeft && b.X+b.W <= a.X ||
					want == SideRight && b.X >= a.X+a.W
				if !valid {
					t.Fatalf("wrong placement: trigger=%+v panel=%+v", a, b)
				}
			})
		}
	}
}

func TestPanelDimensions(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			trigger := ui.ButtonBase().Style(s.Width(80), s.Height(32))
			Card(trigger, open, Props{}, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(20)).Label("content")
			})
		})
	}, 800, 600)
	panel, ok := tt.AccessByRole(ui.RolePopup, "")
	if !ok {
		t.Fatal("panel not found")
	}
	content, ok := tt.Find("content")
	if !ok {
		t.Fatal("content not found")
	}
	if panel.Bounds.W != 256 || content.X-panel.Bounds.X != 10 || content.W != 236 {
		t.Fatalf("unexpected panel dimensions: panel=%+v content=%+v", panel.Bounds, content)
	}
}

func TestAlignmentAndCollision(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, align := range []Align{AlignStart, AlignCenter, AlignEnd} {
			t.Run(fmt.Sprintf("direction=%d/align=%d", direction, align), func(t *testing.T) {
				open := ui.NewSignal(true)
				tt := ui.NewTester(func() {
					theme.Apply()
					ui.Column().Direction(direction).Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						trigger := ui.ButtonBase().Style(s.Width(80), s.Height(32)).Label("trigger")
						Card(trigger, open, Props{Width: 160, Align: align}, func() { ui.Text("Card") })
					})
				}, 800, 600)
				a, _ := tt.AccessByRole(ui.RoleButton, "trigger")
				b, _ := tt.AccessByRole(ui.RolePopup, "")
				delta := float32(0)
				switch align {
				case AlignCenter:
					delta = (b.Bounds.X + b.Bounds.W/2) - (a.Bounds.X + a.Bounds.W/2)
				case AlignStart:
					delta = b.Bounds.X - a.Bounds.X
					if direction == ui.RightToLeft {
						delta = (b.Bounds.X + b.Bounds.W) - (a.Bounds.X + a.Bounds.W)
					}
				case AlignEnd:
					delta = (b.Bounds.X + b.Bounds.W) - (a.Bounds.X + a.Bounds.W)
					if direction == ui.RightToLeft {
						delta = b.Bounds.X - a.Bounds.X
					}
				}
				if delta < -0.5 || delta > 0.5 {
					t.Fatalf("misaligned by %v: trigger=%+v panel=%+v", delta, a.Bounds, b.Bounds)
				}
			})
		}
	}
	t.Run("flips at window edge", func(t *testing.T) {
		open := ui.NewSignal(true)
		tt := ui.NewTester(func() {
			theme.Apply()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(10)).Children(func() {
				trigger := ui.ButtonBase().Style(s.Width(80), s.Height(32)).Label("trigger")
				Card(trigger, open, Props{Side: SideTop, Width: 160}, func() { ui.Text("Card") })
			})
		}, 400, 300)
		a, _ := tt.AccessByRole(ui.RoleButton, "trigger")
		b, _ := tt.AccessByRole(ui.RolePopup, "")
		if b.Bounds.Y < a.Bounds.Y+a.Bounds.H {
			t.Fatalf("panel did not flip below: trigger=%+v panel=%+v", a.Bounds, b.Bounds)
		}
	})
}

// The card shows while the pointer rests on the trigger, with no press.
func TestHoverOpens(t *testing.T) {
	tt, open := newHarness(t)
	tt.MoveTo(ui.Point{X: 60, Y: 50})
	tt.Frame()
	if !open.Peek() {
		t.Fatal("hovering the trigger did not open the card")
	}
	if !tt.HasText("Creates beauty in code.") {
		t.Error("the card's content is not shown")
	}
}

// Leaving the trigger closes the card after the close delay, on its own.
func TestLeaveCloses(t *testing.T) {
	tt, open := newHarness(t)
	tt.MoveTo(ui.Point{X: 60, Y: 50})
	tt.Frame()
	tt.MoveTo(ui.Point{X: 300, Y: 260})
	tt.Frame()
	if !open.Peek() {
		t.Fatal("the card went at once rather than after the delay")
	}
	tt.Advance(defaultCloseDelay)
	if open.Peek() {
		t.Error("the card stayed once the pointer left it")
	}
	// The card fades out once it closes.
	tt.Advance(time.Second)
	if tt.HasText("Creates beauty in code.") {
		t.Error("the card's content is still shown")
	}
}

// Coming back within the delay keeps the card.
func TestReturnKeeps(t *testing.T) {
	tt, open := newHarness(t)
	tt.MoveTo(ui.Point{X: 60, Y: 50})
	tt.Frame()
	tt.MoveTo(ui.Point{X: 300, Y: 260})
	tt.Frame()
	tt.Advance(defaultCloseDelay / 2)
	tt.MoveTo(ui.Point{X: 60, Y: 50})
	tt.Frame()
	tt.Advance(2 * defaultCloseDelay)
	if !open.Peek() {
		t.Error("the card closed though the pointer came back")
	}
}

// The card fades in rather than appearing at once: its text is drawn lighter
// on the frame it opens than it rests.
func TestFadesIn(t *testing.T) {
	tt, _ := newHarness(t)
	tt.MoveTo(ui.Point{X: 60, Y: 50})
	tt.Frame()
	r, ok := tt.Find("Creates beauty in code.")
	if !ok {
		t.Fatal("card text not found")
	}
	ink := func() uint8 {
		img := tt.Image()
		var m uint8 = 255
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				if v := img.RGBAAt(x, y).R; v < m {
					m = v
				}
			}
		}
		return m
	}
	if start := ink(); start < 80 {
		t.Fatalf("the card shows whole at once: R=%d", start)
	}
	tt.Advance(time.Second)
	if end := ink(); end > 60 {
		t.Fatalf("the card did not come to rest: R=%d", end)
	}
}
