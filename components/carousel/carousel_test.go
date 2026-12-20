package carousel

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func harness(index *int) *ui.Tester {
	return ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		p := Props{Index: index}
		ui.Row(c).Fill().Center().Gap(12).Children(func() {
			Prev(c, p, 3)
			Carousel(c, p, []func(){
				func() { ui.Text(c, "Slide One").FontSize(20) },
				func() { ui.Text(c, "Slide Two").FontSize(20) },
				func() { ui.Text(c, "Slide Three").FontSize(20) },
			})
			Next(c, p, 3)
		})
	}, 560, 260)
}

// The arrows step the slides and stop disabled at the ends.
func TestArrows(t *testing.T) {
	index := 0
	tt := harness(&index)
	if err := tt.Click("Previous slide"); err == nil {
		t.Log("previous at the first slide is disabled but still found")
	}
	if index != 0 {
		t.Fatalf("previous at the first slide moved to %d", index)
	}
	if err := tt.Click("Next slide"); err != nil {
		t.Fatal(err)
	}
	if index != 1 {
		t.Fatalf("next left the index at %d", index)
	}
	tt.Advance(400 * time.Millisecond)
	if err := tt.Click("Next slide"); err != nil {
		t.Fatal(err)
	}
	if index != 2 {
		t.Fatalf("second next left the index at %d", index)
	}
	if err := tt.Click("Next slide"); err == nil && index != 2 {
		t.Fatalf("next past the last slide moved to %d", index)
	}
	if err := tt.Click("Previous slide"); err != nil {
		t.Fatal(err)
	}
	if index != 1 {
		t.Fatalf("previous left the index at %d", index)
	}
}

// After the glide, the shown slide is the indexed one, alone in the viewport.
func TestSlideShown(t *testing.T) {
	index := 0
	tt := harness(&index)
	if err := tt.Click("Next slide"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	two, ok := tt.Find("Slide Two")
	if !ok {
		t.Fatal("the second slide is not drawn")
	}
	// The viewport spans x 120..440 (560/2 ± 160); the shown slide's text
	// sits inside it while the neighbors sit outside.
	if two.X < 120 || two.X > 440 {
		t.Fatalf("Slide Two at x=%v, outside the viewport", two.X)
	}
}

// A press drags the track with the pointer; letting go snaps to the
// nearest slide, as Embla's swipe.
func TestDragSnaps(t *testing.T) {
	index := 0
	tt := harness(&index)
	tt.Advance(100 * time.Millisecond)
	// Drag left across most of the viewport: the next slide comes in.
	tt.Press(400, 130)
	for x := 400; x >= 180; x -= 20 {
		tt.Move(float32(x), 130)
		tt.Frame()
	}
	tt.Release(180, 130)
	tt.Advance(400 * time.Millisecond)
	if index != 1 {
		t.Fatalf("a full drag left the index at %d, want 1", index)
	}
	// A short drag snaps back to the shown slide.
	tt.Press(300, 130)
	tt.Move(260, 130)
	tt.Frame()
	tt.Release(260, 130)
	tt.Advance(400 * time.Millisecond)
	if index != 1 {
		t.Fatalf("a short drag moved the index to %d, want 1", index)
	}
}
