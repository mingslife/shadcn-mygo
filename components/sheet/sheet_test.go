package sheet

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	btn "github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestEscapeCloses(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		Slide(open, Props{Side: Right, Title: "Edit profile"}, func() {
			Header("Edit profile", "Make changes here.")
		})
	}, 480, 320)
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Edit profile"); !ok {
		t.Fatal("sheet not exposed while open")
	}
	tt.Key(0, ui.KeyEscape)
	if open.Get() {
		t.Fatal("Escape did not close the sheet")
	}
	tt.Advance(slideDuration / 2)
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Edit profile"); !ok {
		t.Error("sheet went at once rather than sliding out")
	}
	tt.Advance(2 * slideDuration)
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Edit profile"); ok {
		t.Error("sheet stays once it has slid out")
	}
}

// The press that opens the sheet lands outside the panel, so it must not
// count as a backdrop dismissal on the same frame.
func TestClickOpens(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		btn.Button("Open", btn.ButtonProps{Variant: btn.Outline}).OnClick(func() {
			open.Set(true)
		})
		Slide(open, Props{Side: Right, Title: "Edit profile"}, func() {
			Header("Edit profile", "Make changes here.")
		})
	}, 800, 480)
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	if !open.Get() {
		t.Fatal("click did not open the sheet")
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Edit profile"); !ok {
		t.Fatal("sheet did not stay open")
	}
}

// The sheet steps in rather than appearing at once, and steps out again: on
// the frame it opens the panel is clear of its edge and see-through, over a red
// page it slides across.
func TestSlidesIn(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(255, 0, 0)))
		Slide(open, Props{Side: Right, Title: "Edit profile"}, func() {})
	}, 400, 300)
	// Inside the panel at rest, and while it stands the slide off: only its
	// opacity says whether it is there.
	px := func() s.Color {
		p := tt.Image().RGBAAt(200, 150)
		return s.RGB(p.R, p.G, p.B)
	}
	if start := px(); start.G > 60 {
		t.Fatalf("panel shows at once: %+v", start)
	}
	tt.Advance(2 * slideDuration)
	if end := px(); end.G < 250 {
		t.Fatalf("panel did not come to rest: %+v", end)
	}
	open.Set(false)
	tt.Advance(slideDuration / 4)
	if mid := px(); mid.G < 40 || mid.G > 220 {
		t.Errorf("panel vanished instead of sliding out: %+v", mid)
	}
	tt.Advance(2 * slideDuration)
	if gone := px(); gone.G > 40 {
		t.Errorf("panel stays once it has slid out: %+v", gone)
	}
}

// The backdrop closes the sheet, as shadcn's SheetOverlay does.
func TestClickBackdropCloses(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		Slide(open, Props{Side: Right, Size: 200, Title: "Edit profile"}, func() {})
	}, 400, 300)
	tt.ClickAt(ui.Point{X: 20, Y: 150})
	if open.Get() {
		t.Error("a click on the backdrop did not close the sheet")
	}
}

// The backdrop is frosted: stripes behind the sheet blur into grey, where an
// unfrosted dim would leave them black and white.
func TestBackdropFrosted(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			for i := 0; i < 25; i++ {
				col := s.RGB(255, 255, 255)
				if i%2 == 0 {
					col = s.RGB(0, 0, 0)
				}
				ui.Box().Style(s.Position(s.Absolute), s.Left(float32(i*8)), s.Top(0), s.Width(8), s.Height(s.Fill), s.Background(col))
			}
		})
		Slide(open, Props{Side: Right, Size: 40}, func() {})
	}, 200, 200)
	tt.Advance(2 * slideDuration)
	// x=20 is the middle of a black stripe, and x=24 the middle of a white
	// one: blurred, both come to the grey in between.
	for _, x := range []int{20, 24} {
		if v := tt.Image().RGBAAt(x, 100).R; v < 60 || v > 200 {
			t.Errorf("at x=%d the stripes are not frosted: R=%d", x, v)
		}
	}
}

var _ = time.Second
