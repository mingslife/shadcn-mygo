package carousel

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func harness(index *ui.Signal[int]) *ui.Tester {
	return ui.NewTester(func() {
		theme.Apply()
		p := Props{Index: index}
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(12)).Children(func() {
			Prev(p, 3)
			Carousel(p, []func(){
				func() { ui.Text("Slide One").Style(s.FontSize(20)) },
				func() { ui.Text("Slide Two").Style(s.FontSize(20)) },
				func() { ui.Text("Slide Three").Style(s.FontSize(20)) },
			})
			Next(p, 3)
		})
	}, 560, 260)
}

func TestArrows(t *testing.T) {
	index := ui.NewSignal(0)
	tt := harness(index)
	if err := tt.Click("Previous slide"); err == nil {
		t.Log("previous at the first slide is disabled but still found")
	}
	if index.Get() != 0 {
		t.Fatalf("previous at the first slide moved to %d", index.Get())
	}
	if err := tt.Click("Next slide"); err != nil {
		t.Fatal(err)
	}
	if index.Get() != 1 {
		t.Fatalf("next left the index at %d", index.Get())
	}
	tt.Advance(400 * time.Millisecond)
	if err := tt.Click("Next slide"); err != nil {
		t.Fatal(err)
	}
	if index.Get() != 2 {
		t.Fatalf("second next left the index at %d", index.Get())
	}
	if err := tt.Click("Next slide"); err == nil && index.Get() != 2 {
		t.Fatalf("next past the last slide moved to %d", index.Get())
	}
	if err := tt.Click("Previous slide"); err != nil {
		t.Fatal(err)
	}
	if index.Get() != 1 {
		t.Fatalf("previous left the index at %d", index.Get())
	}
}

func TestSlideShown(t *testing.T) {
	index := ui.NewSignal(0)
	tt := harness(index)
	if err := tt.Click("Next slide"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	two, ok := tt.Find("Slide Two")
	if !ok {
		t.Fatal("the second slide is not drawn")
	}
	if two.X < 120 || two.X > 440 {
		t.Fatalf("Slide Two at x=%v, outside the viewport", two.X)
	}
}

func TestDragSnaps(t *testing.T) {
	index := ui.NewSignal(0)
	tt := harness(index)
	tt.Advance(100 * time.Millisecond)
	tt.Press(ui.Point{X: 400, Y: 130}, 0)
	for x := 400; x >= 180; x -= 20 {
		tt.MoveTo(ui.Point{X: float32(x), Y: 130})
		tt.Frame()
	}
	tt.Release(ui.Point{X: 180, Y: 130})
	tt.Advance(400 * time.Millisecond)
	if index.Get() != 1 {
		t.Fatalf("a full drag left the index at %d, want 1", index.Get())
	}
	tt.Press(ui.Point{X: 300, Y: 130}, 0)
	tt.MoveTo(ui.Point{X: 260, Y: 130})
	tt.Frame()
	tt.Release(ui.Point{X: 260, Y: 130})
	tt.Advance(400 * time.Millisecond)
	if index.Get() != 1 {
		t.Fatalf("a short drag moved the index to %d, want 1", index.Get())
	}
}
