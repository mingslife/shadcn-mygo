package resizable

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// drag presses the divider at (x, y), in the gutter the panes leave, and moves
// it by moved in steps, so that every frame sees a part of the move.
func drag(tt *ui.Tester, vertical bool, x, y, moved float32) {
	tt.Press(x, y)
	tt.Frame()
	for i := float32(1); i <= 5; i++ {
		if vertical {
			tt.Move(x, y+moved*i/5)
		} else {
			tt.Move(x+moved*i/5, y)
		}
		tt.Frame()
	}
	if vertical {
		tt.Release(x, y+moved)
	} else {
		tt.Release(x+moved, y)
	}
	tt.Frame()
}

// show builds a group of 400 by 200 with a label in each pane.
func show(c *ui.Context, percent *float32, o Orientation, first, second string) {
	ui.Column(c).Width(400).Height(200).Children(func() {
		Group(c, percent, o, func() {
			Pane(c, func() { ui.Text(c, first) })
		}, func() {
			Pane(c, func() { ui.Text(c, second) })
		})
	})
}

// Dragging the divider right widens the first pane, and the panes sit side by
// side.
func TestDragHorizontal(t *testing.T) {
	share := float32(50)
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		show(c, &share, Horizontal, "One", "Two")
	}, 480, 260)
	drag(tt, false, 200, 100, 60)
	if share <= 50 {
		t.Errorf("dragging right left the first pane at %v%%, want more than 50", share)
	}
	one, ok := tt.Find("One")
	if !ok {
		t.Fatal("the first pane is not drawn")
	}
	two, ok := tt.Find("Two")
	if !ok {
		t.Fatal("the second pane is not drawn")
	}
	if two.X <= one.X {
		t.Errorf("the panes are not side by side: %v and %v", one.X, two.X)
	}
}

// Dragging the divider left narrows the first pane.
func TestDragLeft(t *testing.T) {
	share := float32(50)
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		show(c, &share, Horizontal, "One", "Two")
	}, 480, 260)
	drag(tt, false, 200, 100, -60)
	if share >= 50 {
		t.Errorf("dragging left left the first pane at %v%%, want less than 50", share)
	}
}

// A vertical group stacks the panes over the room it is given, and its divider
// moves down: the split view's Grow(1) is what fills it.
func TestDragVertical(t *testing.T) {
	share := float32(50)
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		show(c, &share, Vertical, "Top", "Bottom")
	}, 480, 320)
	top, ok := tt.Find("Top")
	if !ok {
		t.Fatal("the top pane is not drawn")
	}
	bottom, ok := tt.Find("Bottom")
	if !ok {
		t.Fatal("the bottom pane is not drawn")
	}
	if bottom.Y <= top.Y {
		t.Fatalf("the panes are not stacked: top at %v, bottom at %v", top.Y, bottom.Y)
	}
	// The divider is the 1 DIP line between the panes, just above the second
	// one: press on it, as the split's own handle sits there.
	drag(tt, true, 200, bottom.Y-1, 40)
	if share <= 50 {
		t.Errorf("dragging down left the first pane at %v%%, want more than 50", share)
	}
}

// A vertical group nested in the second pane of a horizontal one divides the
// pane's room, without moving the outer divider.
func TestNestedVerticalDrag(t *testing.T) {
	h, v := float32(50), float32(50)
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Width(420).Height(200).Children(func() {
			Group(c, &h, Horizontal, func() {
				Pane(c, func() { ui.Text(c, "One") })
			}, func() {
				Group(c, &v, Vertical, func() {
					Pane(c, func() { ui.Text(c, "Two") })
				}, func() {
					Pane(c, func() { ui.Text(c, "Three") })
				})
			})
		})
	}, 520, 320)
	two, ok := tt.Find("Two")
	if !ok {
		t.Fatal("the inner group's first pane is not drawn")
	}
	three, ok := tt.Find("Three")
	if !ok {
		t.Fatal("the inner group's second pane is not drawn")
	}
	if three.Y <= two.Y {
		t.Fatalf("the inner panes are not stacked: %v and %v", two.Y, three.Y)
	}
	drag(tt, true, 300, three.Y-1, 40)
	if v <= 50 {
		t.Errorf("dragging down left the inner pane at %v%%, want more than 50", v)
	}
	if h != 50 {
		t.Errorf("dragging the inner divider moved the outer one to %v%%", h)
	}
}

func TestHandleDragKeyboardAndDirection(t *testing.T) {
	for _, tc := range []struct {
		name   string
		dir    ui.Direction
		o      Orientation
		dx, dy float32
		key    ui.Key
	}{
		{"horizontal", ui.LeftToRight, Horizontal, 30, 0, ui.KeyRight},
		{"rtl", ui.RightToLeft, Horizontal, -30, 0, ui.KeyLeft},
		{"vertical", ui.LeftToRight, Vertical, 0, 30, ui.KeyDown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			share := float32(50)
			var first ui.Rect
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				ui.Column(c).Direction(tc.dir).Size(400, 200).Children(func() {
					GroupWithHandle(c, &share, tc.o, func() {
						first = Pane(c, func() {}).Bounds()
					}, func() { Pane(c, func() {}) })
				})
			}, 400, 200)
			tt.Frame()
			x, y := first.X+first.W+.5, first.Y+first.H/2
			if tc.dir == ui.RightToLeft && tc.o == Horizontal {
				x = first.X - .5
			}
			if tc.o == Vertical {
				x, y = first.X+first.W/2, first.Y+first.H+.5
			}
			// A pixel beside the divider is painted only at the grip.
			img := tt.Image()
			if tc.o == Vertical {
				if img.RGBAAt(int(x+8), int(y+1)) == img.RGBAAt(int(x+30), int(y+1)) {
					t.Fatal("horizontal grip is not painted at the divider")
				}
			} else if img.RGBAAt(int(x+1), int(y+8)) == img.RGBAAt(int(x+1), int(y+30)) {
				t.Fatal("vertical grip is not painted at the divider")
			}
			drag(tt, tc.o == Vertical, x, y, tc.dx+tc.dy)
			if share <= 50 {
				t.Fatalf("drag failed: %v", share)
			}
			// The grip follows the rendered divider after dragging.
			tt.Frame()
			x, y = first.X+first.W+.5, first.Y+first.H/2
			if tc.dir == ui.RightToLeft && tc.o == Horizontal {
				x = first.X - .5
			}
			if tc.o == Vertical {
				x, y = first.X+first.W/2, first.Y+first.H+.5
			}
			img = tt.Image()
			if tc.o == Vertical {
				if img.RGBAAt(int(x+8), int(y+1)) == img.RGBAAt(int(x+30), int(y+1)) {
					t.Fatal("horizontal grip did not follow the divider")
				}
			} else if img.RGBAAt(int(x+1), int(y+8)) == img.RGBAAt(int(x+1), int(y+30)) {
				t.Fatal("vertical grip did not follow the divider")
			}
			before := share
			tt.Key(0, tc.key)
			if share <= before {
				t.Fatalf("keyboard did not move divider: %v -> %v", before, share)
			}
		})
	}
}
