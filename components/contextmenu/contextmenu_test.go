package contextmenu

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type harness struct {
	tt   *ui.Tester
	open *ui.Signal[bool]
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	h := &harness{open: ui.NewSignal(false)}
	h.tt = ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(40)).Children(func() {
			area := ui.Box().Style(
				s.Width(320), s.Height(140), s.BorderWidth(1),
				s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
			)
			Area(area, h.open, Props{Width: 180}, func() {
				Item("Back", ItemProps{Shortcut: "⌘["})
				Item("Reload", ItemProps{Shortcut: "⌘R"})
				Separator()
				Item("Inspect", ItemProps{})
			})
		})
	}, 400, 240)
	return h
}

func TestOpensAtPointer(t *testing.T) {
	h := newHarness(t)
	h.tt.RightClickAt(ui.Point{X: 200, Y: 100})
	if !h.open.Get() {
		t.Fatal("right-clicking the area did not open the menu")
	}
	r, ok := h.tt.Find("Back")
	if !ok {
		t.Fatal("the menu's items are not shown")
	}
	if r.X < 205 || r.X > 220 {
		t.Errorf("the menu is at x=%v, want it at the press at x=200", r.X)
	}
	if r.Y < 104 || r.Y > 125 {
		t.Errorf("the menu is at y=%v, want it below the press at y=100", r.Y)
	}
}

func TestFollowsPointer(t *testing.T) {
	h := newHarness(t)
	h.tt.RightClickAt(ui.Point{X: 200, Y: 100})
	h.tt.RightClickAt(ui.Point{X: 60, Y: 60})
	r, ok := h.tt.Find("Back")
	if !ok {
		t.Fatal("the menu closed rather than moving")
	}
	if r.X < 65 || r.X > 80 {
		t.Errorf("the menu is at x=%v, want it at the second press at x=60", r.X)
	}
	if r.Y < 64 || r.Y > 85 {
		t.Errorf("the menu is at y=%v, want it below the second press at y=60", r.Y)
	}
}

func TestPressElsewhereCloses(t *testing.T) {
	h := newHarness(t)
	h.tt.RightClickAt(ui.Point{X: 200, Y: 100})
	h.tt.ClickAt(ui.Point{X: 20, Y: 220})
	if h.open.Get() {
		t.Error("a press away from the menu did not close it")
	}
}

func TestEscapeCloses(t *testing.T) {
	h := newHarness(t)
	h.tt.RightClickAt(ui.Point{X: 200, Y: 100})
	h.tt.Key(0, ui.KeyEscape)
	if h.open.Get() {
		t.Error("Escape did not close the menu")
	}
}
