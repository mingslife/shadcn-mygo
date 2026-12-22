package contextmenu

import (
	"testing"
	"time"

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
		tk := theme.TokensOf()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(40)).Children(func() {
			// TODO(mygo 1.0): .Border(tk.Border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			area := ui.Box().Style(s.Width(320), s.Height(140), s.BorderWidth(1), s.BorderColor(tk.Border))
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

// The menu opens where the secondary button pressed, not at a corner of the
// area it belongs to: the area starts at (40, 40), so pressing at (200, 100)
// puts the first item just below and right of that point.
func TestOpensAtPointer(t *testing.T) {
	h := newHarness(t)
	h.tt.RightClickAt(ui.Point{X: 200, Y: 100})
	h.tt.Advance(50 * time.Millisecond)
	h.tt.Frame()
	if !h.open.Peek() {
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
	h.tt.RightClickAt(ui.Point{X: 200, Y: 100})
	h.tt.Advance(50 * time.Millisecond)
	h.tt.Frame()
	// Away from the panel that the first press opened, inside the area and
	// with room below for the panel.
	h.tt.RightClickAt(ui.Point{X: 60, Y: 60})
	h.tt.Advance(50 * time.Millisecond)
	h.tt.Frame()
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
	h.tt.RightClickAt(ui.Point{X: 200, Y: 100})
	h.tt.Advance(50 * time.Millisecond)
	h.tt.Frame()
	h.tt.ClickAt(ui.Point{X: 20, Y: 220})
	if h.open.Peek() {
		t.Error("a press away from the menu did not close it")
	}
}

// Escape closes the menu.
func TestEscapeCloses(t *testing.T) {
	h := newHarness(t)
	h.tt.RightClickAt(ui.Point{X: 200, Y: 100})
	h.tt.Advance(50 * time.Millisecond)
	h.tt.Frame()
	h.tt.Key(0, ui.KeyEscape)
	if h.open.Peek() {
		t.Error("Escape did not close the menu")
	}
}

// A menu opened too near the bottom of the window flips above the pointer
// rather than being squeezed; one longer than either side has room for
// caps to the window and scrolls inside it.
func TestFlipThenCapAndScroll(t *testing.T) {
	// Short menu, click near the bottom: it flips above, whole.
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		box := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
		Area(box, open, Props{}, func() {
			Item("Back", ItemProps{})
			Item("Forward", ItemProps{})
			Item("Reload", ItemProps{})
		})
	}, 400, 300)
	tt.RightClickAt(ui.Point{X: 200, Y: 280})
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	r, ok := tt.Find("Reload")
	if !ok {
		t.Fatal("menu did not open")
	}
	// Shifted up, the whole menu shows inside the window: no row past the
	// bottom edge, no scroll while the window can hold it.
	if r.Y+r.H > 292 {
		t.Fatalf("menu spills past the window: bottom=%v window=300", r.Y+r.H)
	}

	// The docs' Groups menu (11 rows) right-clicked low in a 481-tall
	// window: more room above than below, so it flips above the pointer
	// whole — no scroll appears while either side still has room.
	open = ui.NewSignal(false)
	tt = ui.NewTester(func() {
		theme.Apply()
		box := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
		Area(box, open, Props{}, func() {
			for _, l := range []string{"New File", "Open File", "Save", "Undo", "Redo", "Cut", "Copy", "Paste", "Delete"} {
				Item(l, ItemProps{})
			}
		})
	}, 980, 481)
	tt.RightClickAt(ui.Point{X: 532, Y: 445})
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	last, ok := tt.Find("Delete")
	if !ok {
		t.Fatal("menu did not open")
	}
	// The window holds the whole menu once shifted up: every row inside,
	// no scroll. (Layout positions: the last row's bottom must fit.)
	if last.Y+last.H > 473 {
		t.Fatalf("menu spills past the window: last bottom=%v window=481", last.Y+last.H)
	}
	first, _ := tt.Find("New File")
	if first.Y < 8 {
		t.Fatalf("shifted menu runs off the top of the window: top=%v", first.Y)
	}

	// Neither side alone holds the menu, but the window does: it shifts
	// up to use the room both above and below, whole, without scrolling.
	open = ui.NewSignal(false)
	tt = ui.NewTester(func() {
		theme.Apply()
		box := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
		Area(box, open, Props{}, func() {
			for _, l := range []string{"New File", "Open File", "Save", "Undo", "Redo", "Cut", "Copy", "Paste", "Delete"} {
				Item(l, ItemProps{})
			}
		})
	}, 400, 400)
	tt.RightClickAt(ui.Point{X: 200, Y: 200})
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	// The shift reads the laid height once the entrance settles.
	tt.Advance(300 * time.Millisecond)
	last, ok = tt.Find("Delete")
	if !ok || last.Y+last.H > 392 {
		t.Fatalf("menu did not shift into the window: last=%v ok=%v window=400", last, ok)
	}
	first, _ = tt.Find("New File")
	if first.Y < 8 {
		t.Fatalf("shifted menu runs off the top: top=%v", first.Y)
	}
	// The wheel must not scroll it: everything already shows.
	tt.MoveTo(ui.Point{X: 220, Y: 250})
	tt.Frame()
	before := tt.Image()
	tt.Scroll(ui.Point{X: 220, Y: 250}, 0, 200)
	tt.Advance(500 * time.Millisecond)
	after := tt.Image()
	changed := 0
	bb := before.Bounds()
	for y := bb.Min.Y; y < bb.Max.Y; y += 2 {
		for x := bb.Min.X; x < bb.Max.X; x += 2 {
			r1, g1, b1, _ := before.At(x, y).RGBA()
			r2, g2, b2, _ := after.At(x, y).RGBA()
			if r1 != r2 || g1 != g2 || b1 != b2 {
				changed++
			}
		}
	}
	if changed > 0 {
		t.Fatal("menu scrolled though the window holds it whole")
	}

	// Twenty items in a short window: capped, and the wheel scrolls it.
	open = ui.NewSignal(false)
	tt = ui.NewTester(func() {
		theme.Apply()
		box := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
		Area(box, open, Props{Width: 160}, func() {
			for i := 0; i < 20; i++ {
				Item("Item "+string(rune('A'+i)), ItemProps{})
			}
		})
	}, 240, 200)
	tt.RightClickAt(ui.Point{X: 120, Y: 100})
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	// Find reports layout positions, so the cap is proven by the panel
	// scrolling at all: a panel free to grow would never scroll.
	before = tt.Image()
	tt.Scroll(ui.Point{X: 120, Y: 100}, 0, 200)
	tt.Advance(500 * time.Millisecond)
	after = tt.Image()
	changed = 0
	b := before.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y += 2 {
		for x := b.Min.X; x < b.Max.X; x += 2 {
			r1, g1, b1, _ := before.At(x, y).RGBA()
			r2, g2, b2, _ := after.At(x, y).RGBA()
			if r1 != r2 || g1 != g2 || b1 != b2 {
				changed++
			}
		}
	}
	if changed == 0 {
		t.Fatal("capped menu did not scroll inside the window")
	}
}

// The docs' Sides grid is centered in the window. The row's offset must
// not be added to the press, even when switching between different rows.
func TestSidesInCenteredGrid(t *testing.T) {
	sides := [4]Side{SideTop, SideRight, SideBottom, SideLeft}
	open := [4]*ui.Signal[bool]{ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)}
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(func() {
			ui.Column().Style(s.Gap(16)).Children(func() {
				for row := range 2 {
					ui.Row().Style(s.Gap(16)).Children(func() {
						for col := range 2 {
							i := row*2 + col
							area := ui.Box().Style(s.Width(184), s.Height(104))
							Area(area, open[i], Props{Side: sides[i]}, func() {
								Item("Back", ItemProps{})
								Item("Forward", ItemProps{})
								Item("Reload", ItemProps{})
							})
						}
					})
				}
			})
		})
	}, 638, 340)

	for i, spot := range []ui.Point{{X: 210, Y: 120}, {X: 430, Y: 108}, {X: 225, Y: 220}, {X: 408, Y: 231}} {
		tt.RightClickAt(spot)
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
		info, ok := tt.AccessByRole(ui.RolePopup, "")
		panel := info.Bounds
		if !open[i].Peek() || !ok || panel.W == 0 || panel.H == 0 {
			t.Fatalf("side %v did not open at %v", sides[i], spot)
		}
		x, y := panel.X, panel.Y
		switch sides[i] {
		case SideTop:
			y += panel.H
		case SideLeft:
			x += panel.W
		}
		if dx, dy := x-spot.X, y-spot.Y; dx < -1 || dx > 1 || dy < -1 || dy > 1 {
			t.Errorf("side %v: panel %v meets pointer at (%v, %v), want %v", sides[i], panel, x, y, spot)
		}
		tt.Key(0, ui.KeyEscape)
	}
}

// A side places the menu on that side of the press, not off the area's edge:
// the anchor of a context menu is the pointer, as Base UI's positioner.
func TestSidesAnchorAtPointer(t *testing.T) {
	for _, tc := range []struct {
		name  string
		side  Side
		check func(t *testing.T, first ui.Rect)
	}{
		{"top", SideTop, func(t *testing.T, r ui.Rect) {
			if r.Y > 140 {
				t.Errorf("side top: item at y=%v, want the menu above the press at y=150", r.Y)
			}
		}},
		{"bottom", SideBottom, func(t *testing.T, r ui.Rect) {
			if r.Y < 150 {
				t.Errorf("side bottom: item at y=%v, want the menu below the press at y=150", r.Y)
			}
		}},
		{"right", SideRight, func(t *testing.T, r ui.Rect) {
			if r.X < 200 {
				t.Errorf("side right: item at x=%v, want the menu right of the press at x=200", r.X)
			}
		}},
		{"left", SideLeft, func(t *testing.T, r ui.Rect) {
			if r.X > 200 {
				t.Errorf("side left: item at x=%v, want the menu left of the press at x=200", r.X)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				theme.Apply()
				tk := theme.TokensOf()
				// TODO(mygo 1.0): .Border(tk.Border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				area := ui.Box().Style(s.Width(400), s.Height(300), s.BorderWidth(1), s.BorderColor(tk.Border))
				Area(area, open, Props{Side: tc.side}, func() {
					Item("Back", ItemProps{})
					Item("Forward", ItemProps{})
					Item("Reload", ItemProps{})
				})
			}, 400, 300)
			tt.RightClickAt(ui.Point{X: 200, Y: 150})
			tt.Advance(50 * time.Millisecond)
			tt.Frame()
			r, ok := tt.Find("Back")
			if !ok {
				t.Fatal("the menu did not open")
			}
			tc.check(t, r)
		})
	}
}

// Flip only the axis that runs out of room, keeping a corner at the press.
func TestSidesStayInWindow(t *testing.T) {
	for _, tc := range []struct {
		name        string
		side        Side
		x, y        float32
		left, above bool
	}{
		{"top near right", SideTop, 380, 150, true, true},
		{"right near bottom", SideRight, 200, 280, false, true},
		{"bottom near right", SideBottom, 380, 150, true, false},
		{"left near bottom", SideLeft, 200, 280, true, true},
		{"top near top", SideTop, 200, 20, false, false},
		{"bottom near bottom", SideBottom, 200, 280, false, true},
		{"right near right", SideRight, 380, 150, true, false},
		{"left near left", SideLeft, 20, 150, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				theme.Apply()
				tk := theme.TokensOf()
				area := ui.Box().Style(s.Width(400), s.Height(300), s.BorderWidth(1), s.BorderColor(tk.Border))
				Area(area, open, Props{Side: tc.side}, func() {
					Item("Back", ItemProps{})
					Item("Forward", ItemProps{})
					Item("Reload", ItemProps{})
				})
			}, 400, 300)
			tt.RightClickAt(ui.Point{X: tc.x, Y: tc.y})
			tt.Advance(100 * time.Millisecond)
			tt.Frame()
			info, ok := tt.AccessByRole(ui.RolePopup, "")
			panel := info.Bounds
			if !open.Peek() || !ok || panel.W == 0 || panel.H == 0 {
				t.Fatal("the menu did not open")
			}
			switch tc.side {
			case SideTop, SideBottom:
				wantY := tc.y
				if tc.above {
					wantY -= panel.H
				}
				if d := panel.Y - wantY; d < -1 || d > 1 {
					t.Errorf("panel %v, want Y=%v", panel, wantY)
				}
			case SideLeft, SideRight:
				wantX := tc.x
				if tc.left {
					wantX -= panel.W
				}
				if d := panel.X - wantX; d < -1 || d > 1 {
					t.Errorf("panel %v, want X=%v", panel, wantX)
				}
			}
			if panel.X < 8 || panel.Y < 8 || panel.X+panel.W > 392 || panel.Y+panel.H > 292 {
				t.Errorf("the menu spills out of the window: %v", panel)
			}
		})
	}
}
