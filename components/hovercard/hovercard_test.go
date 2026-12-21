package hovercard

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func newHarness(t *testing.T) (*ui.Tester, *bool) {
	t.Helper()
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		tk := theme.TokensOf(c)
		ui.Column(c).Fill().Padding(40).Children(func() {
			trigger := ui.Box(c).Size(80, 24).Background(tk.Border).Label("trigger")
			Card(c, trigger, &open, Props{}, func() {
				ui.Text(c, "Creates beauty in code.").FontSize(14)
			})
		})
	}, 400, 300)
	return tt, &open
}

func TestTriggerDelayAndCancellation(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(40).Children(func() {
			trigger := ui.Box(c).Size(80, 24)
			Card(c, trigger, &open, Props{Delay: 100 * time.Millisecond}, func() { ui.Text(c, "Content") })
		})
	}, 400, 300)
	tt.Move(60, 50)
	tt.Advance(50 * time.Millisecond)
	if open {
		t.Fatal("opened before the trigger delay")
	}
	tt.Move(300, 260)
	tt.Advance(100 * time.Millisecond)
	if open {
		t.Fatal("opened after leaving the trigger")
	}
	tt.Move(60, 50)
	tt.Advance(50 * time.Millisecond)
	if open {
		t.Fatal("re-entry reused the previous delay")
	}
	tt.Advance(60 * time.Millisecond)
	if !open {
		t.Fatal("did not open after the trigger delay")
	}
}

func TestPlacement(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, side := range []Side{SideBottom, SideTop, SideLeft, SideRight, SideInlineStart, SideInlineEnd} {
			t.Run(fmt.Sprintf("direction=%d/side=%d", direction, side), func(t *testing.T) {
				open := true
				tt := ui.NewTester(func(c *ui.Context) {
					theme.Apply(c)
					ui.Column(c).Direction(direction).Fill().Center().Children(func() {
						trigger := ui.ButtonBase(c).Size(80, 32).Label("trigger")
						Card(c, trigger, &open, Props{Side: side, Width: 160}, func() {
							ui.Text(c, "Card")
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

func TestAlignmentAndCollision(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, align := range []Align{AlignStart, AlignCenter, AlignEnd} {
			t.Run(fmt.Sprintf("direction=%d/align=%d", direction, align), func(t *testing.T) {
				open := true
				tt := ui.NewTester(func(c *ui.Context) {
					theme.Apply(c)
					ui.Column(c).Direction(direction).Fill().Center().Children(func() {
						trigger := ui.ButtonBase(c).Size(80, 32).Label("trigger")
						Card(c, trigger, &open, Props{Width: 160, Align: align}, func() { ui.Text(c, "Card") })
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
		open := true
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Apply(c)
			ui.Column(c).Fill().Padding(10).Children(func() {
				trigger := ui.ButtonBase(c).Size(80, 32).Label("trigger")
				Card(c, trigger, &open, Props{Side: SideTop, Width: 160}, func() { ui.Text(c, "Card") })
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
	tt.Move(60, 50)
	tt.Frame()
	if !*open {
		t.Fatal("hovering the trigger did not open the card")
	}
	if !tt.HasText("Creates beauty in code.") {
		t.Error("the card's content is not shown")
	}
}

// Leaving the trigger closes the card after the close delay, on its own.
func TestLeaveCloses(t *testing.T) {
	tt, open := newHarness(t)
	tt.Move(60, 50)
	tt.Frame()
	tt.Move(300, 260)
	tt.Frame()
	if !*open {
		t.Fatal("the card went at once rather than after the delay")
	}
	tt.Advance(defaultCloseDelay)
	if *open {
		t.Error("the card stayed once the pointer left it")
	}
	// The card fades out once it closes.
	tt.Advance(2 * fade.Duration)
	if tt.HasText("Creates beauty in code.") {
		t.Error("the card's content is still shown")
	}
}

// Coming back within the delay keeps the card.
func TestReturnKeeps(t *testing.T) {
	tt, open := newHarness(t)
	tt.Move(60, 50)
	tt.Frame()
	tt.Move(300, 260)
	tt.Frame()
	tt.Advance(defaultCloseDelay / 2)
	tt.Move(60, 50)
	tt.Frame()
	tt.Advance(2 * defaultCloseDelay)
	if !*open {
		t.Error("the card closed though the pointer came back")
	}
}

// The card fades in rather than appearing at once: its text is drawn lighter
// on the frame it opens than it rests.
func TestFadesIn(t *testing.T) {
	tt, _ := newHarness(t)
	tt.Move(60, 50)
	tt.Frame()
	// The text sits a step below the trigger, which starts at (40, 40).
	ink := func() uint8 { return tt.Image().RGBAAt(70, 88).R }
	if start := ink(); start < 80 {
		t.Fatalf("the card shows whole at once: R=%d", start)
	}
	tt.Advance(2 * fade.Duration)
	if end := ink(); end > 60 {
		t.Fatalf("the card did not come to rest: R=%d", end)
	}
}
