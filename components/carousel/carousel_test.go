package carousel

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/direction"
	"github.com/mingslife/shadcn-mygo/theme"
)

// rtlHarness centers a carousel under RightToLeft, as the docs' RTL example.
func rtlHarness(index *ui.Signal[int]) *ui.Tester {
	return ui.NewTester(func() {
		theme.Apply()
		direction.Provider(direction.RightToLeft, func() {
			p := Props{Index: index}
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(12)).Children(func() {
				Prev(p, 3)
				Carousel(p, []func(){
					func() { ui.Text("A").Style(s.FontSize(20)) },
					func() { ui.Text("B").Style(s.FontSize(20)) },
					func() { ui.Text("C").Style(s.FontSize(20)) },
				})
				Next(p, 3)
			})
		})
	}, 560, 260)
}

// In RTL the first slide sits at the right, later slides extend left, and
// Next brings the next (left) slide to the right-hand position.
func TestRTLOrderAndStep(t *testing.T) {
	index := ui.NewSignal(0)
	tt := rtlHarness(index)
	a, ok := tt.Find("A")
	if !ok {
		t.Fatal("slide A not drawn")
	}
	b, ok := tt.Find("B")
	if !ok {
		t.Fatal("slide B not drawn")
	}
	if a.X <= b.X {
		t.Fatalf("RTL order wrong: A at %v should be right of B at %v", a.X, b.X)
	}
	if a.X < 120 || a.X+a.W > 440 {
		t.Fatalf("first RTL slide at x=%v..%v, outside the viewport", a.X, a.X+a.W)
	}
	ac := a.X + a.W/2
	step := 320
	if err := tt.Click("Next slide"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	b, _ = tt.Find("B")
	if math.Abs(float64(b.X+b.W/2-ac)) > 1 {
		t.Fatalf("after Next, B center at %v, want %v (step %d)", b.X+b.W/2, ac, step)
	}
	if index.Get() != 1 {
		t.Fatalf("Next left index at %d, want 1", index.Get())
	}
}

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
	if two.X != 120 {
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

// Releasing the drag snaps from where the slide was let go: the track does
// not jump back to the old slide and replay the whole move.
func TestDragReleaseContinuesFromPointer(t *testing.T) {
	index := ui.NewSignal(0)
	tt := harness(index)
	tt.Advance(100 * time.Millisecond)
	tt.Press(ui.Point{X: 400, Y: 130}, 0)
	for x := 400; x >= 180; x -= 20 {
		tt.MoveTo(ui.Point{X: float32(x), Y: 130})
		tt.Frame()
	}
	tt.Release(ui.Point{X: 180, Y: 130})
	// One frame later the slide is still near the dragged position (x≈220),
	// not back at the old slide's edge (x=440).
	tt.Advance(16 * time.Millisecond)
	two, ok := tt.Find("Slide Two")
	if !ok {
		t.Fatal("the second slide is not drawn")
	}
	if two.X > 330 {
		t.Fatalf("after release Slide Two at x=%v, restarted from the old slide", two.X)
	}
	tt.Advance(400 * time.Millisecond)
	two, _ = tt.Find("Slide Two")
	if two.X != 120 {
		t.Fatalf("settled Slide Two at x=%v, want 120", two.X)
	}
}
