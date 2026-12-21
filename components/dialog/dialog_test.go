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
	if open.Get() {
		t.Error("Escape did not close the dialog")
	}
}

func newHarness(t *testing.T) (*ui.Tester, *ui.Signal[bool]) {
	t.Helper()
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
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

func TestFades(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(255, 0, 0)))
		Dialog(open, Props{Title: "Edit profile"}, func() {
			Header("Edit profile", "Make changes here.")
		})
	}, 600, 400)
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

func TestBackdropCloses(t *testing.T) {
	tt, open := newHarness(t)
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	tt.ClickAt(ui.Point{X: 20, Y: 380})
	if open.Get() {
		t.Error("a press on the backdrop did not close the dialog")
	}
}
