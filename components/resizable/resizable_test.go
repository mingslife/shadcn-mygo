package resizable

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func drag(tt *ui.Tester, vertical bool, x, y, moved float32) {
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Frame()
	for i := float32(1); i <= 5; i++ {
		if vertical {
			tt.MoveTo(ui.Point{X: x, Y: y + moved*i/5})
		} else {
			tt.MoveTo(ui.Point{X: x + moved*i/5, Y: y})
		}
		tt.Frame()
	}
	if vertical {
		tt.Release(ui.Point{X: x, Y: y + moved})
	} else {
		tt.Release(ui.Point{X: x + moved, Y: y})
	}
	tt.Frame()
}

func show(percent *ui.Signal[float32], o Orientation, first, second string) {
	ui.Column().Style(s.Width(400), s.Height(200)).Children(func() {
		Group(percent, o, func() {
			Pane(func() { ui.Text(first) })
		}, func() {
			Pane(func() { ui.Text(second) })
		})
	})
}

func TestDragHorizontal(t *testing.T) {
	share := ui.NewSignal(float32(50))
	tt := ui.NewTester(func() {
		theme.Apply()
		show(share, Horizontal, "One", "Two")
	}, 480, 260)
	drag(tt, false, 200, 100, 60)
	if share.Get() <= 50 {
		t.Errorf("dragging right left the first pane at %v%%, want more than 50", share.Get())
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

func TestDragLeft(t *testing.T) {
	share := ui.NewSignal(float32(50))
	tt := ui.NewTester(func() {
		theme.Apply()
		show(share, Horizontal, "One", "Two")
	}, 480, 260)
	drag(tt, false, 200, 100, -60)
	if share.Get() >= 50 {
		t.Errorf("dragging left left the first pane at %v%%, want less than 50", share.Get())
	}
}

func TestDragVertical(t *testing.T) {
	share := ui.NewSignal(float32(50))
	tt := ui.NewTester(func() {
		theme.Apply()
		show(share, Vertical, "Top", "Bottom")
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
	drag(tt, true, 200, bottom.Y-1, 40)
	if share.Get() <= 50 {
		t.Errorf("dragging down left the first pane at %v%%, want more than 50", share.Get())
	}
}

func TestNestedVerticalDrag(t *testing.T) {
	h, v := ui.NewSignal(float32(50)), ui.NewSignal(float32(50))
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(420), s.Height(200)).Children(func() {
			Group(h, Horizontal, func() {
				Pane(func() { ui.Text("One") })
			}, func() {
				Group(v, Vertical, func() {
					Pane(func() { ui.Text("Two") })
				}, func() {
					Pane(func() { ui.Text("Three") })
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
	if v.Get() <= 50 {
		t.Errorf("dragging down left the inner pane at %v%%, want more than 50", v.Get())
	}
	if h.Get() != 50 {
		t.Errorf("dragging the inner divider moved the outer one to %v%%", h.Get())
	}
}
