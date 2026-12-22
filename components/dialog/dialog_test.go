package dialog

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/internal/modal"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestOpenShowsPanelAndEscapeCloses(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			Dialog(open, Props{Title: "Edit profile"}, func() {
				Header("Edit profile", "Make changes to your profile here.")
			})
		})
	}, 480, 320)
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Edit profile"); !ok {
		t.Fatal("dialog not exposed while open")
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Error("Escape did not close the dialog")
	}
}

func newHarness(t *testing.T) (*ui.Tester, *ui.Signal[bool]) {
	t.Helper()
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			// TODO(mygo 1.0): this handler changes open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			ui.Button("Open").OnClick(func() {
				open.Set(true)
			})
			Dialog(open, Props{Title: "Edit profile"}, func() {
				Header("Edit profile", "Make changes here.")
			})
		})
	}, 600, 400)
	return tt, open
}

// The dialog fades in rather than appearing at once, and fades out again after
// it closes: over a red page, the panel shows nothing of itself on its first
// frame, and the page shows through it halfway out.
func TestFades(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(255, 0, 0)))
		Dialog(open, Props{Title: "Edit profile"}, func() {
			Header("Edit profile", "Make changes here.")
		})
	}, 600, 400)
	// The panel covers the middle of the window.
	px := func() s.Color {
		p := tt.Image().RGBAAt(300, 200)
		return s.RGB(p.R, p.G, p.B)
	}
	if start := px(); start.G > 60 {
		t.Fatalf("the panel shows whole at once: %+v", start)
	}
	tt.Advance(2 * modal.Duration)
	if end := px(); end.G < 250 {
		t.Fatalf("the panel did not come to rest: %+v", end)
	}
	open.Set(false)
	tt.Advance(modal.Duration / 2)
	if mid := px(); mid.G < 20 || mid.G > 250 {
		t.Errorf("the panel vanished instead of fading out: %+v", mid)
	}
	tt.Advance(2 * modal.Duration)
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Edit profile"); ok {
		t.Error("the dialog stays once it has faded out")
	}
}

// The backdrop is frosted: stripes behind the dialog blur into grey, where an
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
		Dialog(open, Props{Width: 100, Title: "T"}, func() {})
	}, 200, 200)
	tt.Advance(2 * modal.Duration)
	for _, x := range []int{20, 24} {
		if v := tt.Image().RGBAAt(x, 100).R; v < 60 || v > 200 {
			t.Errorf("at x=%d the stripes are not frosted: R=%d", x, v)
		}
	}
}

// A press on the backdrop closes the dialog.
func TestBackdropCloses(t *testing.T) {
	tt, open := newHarness(t)
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	tt.ClickAt(ui.Point{X: 20, Y: 380})
	if open.Peek() {
		t.Error("a press on the backdrop did not close the dialog")
	}
}

func TestCloseButton(t *testing.T) {
	for _, tc := range []struct {
		name string
		dir  ui.Direction
		hide bool
	}{
		{"right", ui.LeftToRight, false},
		{"left", ui.RightToLeft, false},
		{"hidden", ui.LeftToRight, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			tt := ui.NewTester(func() {
				theme.Apply()
				ui.Column().Direction(tc.dir).Children(func() {
					Dialog(open, Props{Title: "Title", HideClose: tc.hide}, func() {
						Header("Title", "Description")
					})
				})
			}, 340, 320)
			tt.Advance(2 * modal.Duration)
			panel, ok := tt.AccessByRole(ui.RoleDialog, "Title")
			if !ok || panel.Bounds.W != 308 {
				t.Fatalf("expected 16px viewport insets, got %v", panel.Bounds)
			}
			button, ok := tt.AccessByRole(ui.RoleButton, "Close")
			if ok == tc.hide {
				t.Fatalf("close button present: %v", ok)
			}
			if tc.hide {
				tt.Key(0, ui.KeyEscape)
			} else {
				b, p := button.Bounds, panel.Bounds
				inset := p.X + p.W - (b.X + b.W)
				if tc.dir == ui.RightToLeft {
					inset = b.X - p.X
				}
				if inset < 8 || inset > 9 || b.Y-p.Y < 8 || b.Y-p.Y > 9 {
					t.Fatalf("wrong corner: button %v, panel %v", b, p)
				}
				tt.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
			}
			if open.Peek() {
				t.Fatal("dialog did not close")
			}
		})
	}
}
