package contextmenu

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type harness struct {
	tt   *ui.Tester
	open bool
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	h := &harness{}
	h.tt = ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		tk := theme.TokensOf(c)
		ui.Column(c).Fill().Padding(40).Children(func() {
			area := ui.Box(c).Width(320).Height(140).Border(1, tk.Border)
			Area(c, area, &h.open, Props{Width: 180}, func() {
				Item(c, "Back", ItemProps{Shortcut: "⌘["})
				Item(c, "Reload", ItemProps{Shortcut: "⌘R"})
				Separator(c)
				Item(c, "Inspect", ItemProps{})
			})
		})
	}, 400, 240)
	return h
}

// The menu opens where the secondary button pressed, not at a corner of the
// area it belongs to: the area starts at (40, 40), so pressing at (200, 100)
// puts the first item just below and right of that point.
func TestOpensAtPointer(t *testing.T) {
	h := newHarness(t)
	h.tt.RightClickAt(200, 100)
	if !h.open {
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

// Right-clicking elsewhere in the area moves the menu there.
func TestFollowsPointer(t *testing.T) {
	h := newHarness(t)
	h.tt.RightClickAt(200, 100)
	// Away from the panel that the first press opened, inside the area and
	// with room below for the panel.
	h.tt.RightClickAt(60, 60)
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

// A press elsewhere closes the menu.
func TestPressElsewhereCloses(t *testing.T) {
	h := newHarness(t)
	h.tt.RightClickAt(200, 100)
	h.tt.ClickAt(20, 220)
	if h.open {
		t.Error("a press away from the menu did not close it")
	}
}

// Escape closes the menu.
func TestEscapeCloses(t *testing.T) {
	h := newHarness(t)
	h.tt.RightClickAt(200, 100)
	h.tt.Key(0, ui.KeyEscape)
	if h.open {
		t.Error("Escape did not close the menu")
	}
}
