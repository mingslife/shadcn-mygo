package dropdownmenu

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// A submenu opens on hover and shows its items to the right of its row.
func TestSubMenuHover(t *testing.T) {
	open, sub := ui.NewSignal(false), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			Menu(ui.Button("Open"), open, Props{Width: 200}, func() {
				Item("Back", ItemProps{Shortcut: "⌘["})
				SubMenu("More Tools", sub, func() {
					Item("Save Page…", ItemProps{Shortcut: "⌘S"})
				})
			})
		})
	}, 720, 360)
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	row, ok := tt.Find("More Tools")
	if !ok {
		t.Fatal("the submenu's row is not shown")
	}
	tt.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
	tt.Frame()
	if !sub.Peek() {
		t.Fatal("hovering the row did not open the submenu")
	}
	item, ok := tt.Find("Save Page…")
	if !ok {
		t.Fatal("the submenu's items are not shown")
	}
	if item.X <= row.X {
		t.Errorf("the submenu is at x=%v, not right of its row at x=%v", item.X, row.X)
	}
}

// Clicking the row toggles the submenu.
func TestSubMenuClickToggles(t *testing.T) {
	open, sub := ui.NewSignal(false), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			Menu(ui.Button("Open"), open, Props{Width: 200}, func() {
				SubMenu("More Tools", sub, func() {
					Item("Save Page…", ItemProps{})
				})
			})
		})
	}, 720, 360)
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	// The pointer rests on the row, so hover opens first; the click toggles
	// it shut, and a second click opens it again.
	if err := tt.Click("More Tools"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if sub.Peek() {
		t.Fatal("clicking the hover-open row did not close the submenu")
	}
	if err := tt.Click("More Tools"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !sub.Peek() {
		t.Fatal("clicking the row again did not open the submenu")
	}
	if _, ok := tt.Find("Save Page…"); !ok {
		t.Fatal("the submenu's items are not shown")
	}
}

// Leaving the row and the panel closes the submenu after the hover grace.
func TestSubMenuClosesAfterLeave(t *testing.T) {
	open, sub := ui.NewSignal(false), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			Menu(ui.Button("Open"), open, Props{Width: 200}, func() {
				SubMenu("More Tools", sub, func() {
					Item("Save Page…", ItemProps{})
				})
			})
		})
	}, 720, 360)
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	row, ok := tt.Find("More Tools")
	if !ok {
		t.Fatal("the submenu's row is not shown")
	}
	tt.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
	tt.Frame()
	if !sub.Peek() {
		t.Fatal("hovering the row did not open the submenu")
	}
	tt.MoveTo(ui.Point{X: 5, Y: 5})
	tt.Frame()
	if !sub.Peek() {
		t.Fatal("the submenu closed before the hover grace elapsed")
	}
	tt.Advance(400 * time.Millisecond)
	if sub.Peek() {
		t.Fatal("the submenu stayed open after the pointer left and the grace elapsed")
	}
}

// A click-closed submenu stays shut while the pointer rests on the row, and
// opens again on a fresh hover.
func TestSubMenuClickCloseHoldsUnderHover(t *testing.T) {
	open, sub := ui.NewSignal(false), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			Menu(ui.Button("Open"), open, Props{Width: 200}, func() {
				SubMenu("More Tools", sub, func() {
					Item("Save Page…", ItemProps{})
				})
			})
		})
	}, 720, 360)
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	row0, ok := tt.Find("More Tools")
	if !ok {
		t.Fatal("the submenu's row is not shown")
	}
	tt.MoveTo(ui.Point{X: row0.X + row0.W/2, Y: row0.Y + row0.H/2})
	tt.Frame()
	if !sub.Peek() {
		t.Fatal("hovering the row did not open the submenu")
	}
	if err := tt.Click("More Tools"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if sub.Peek() {
		t.Fatal("the click-closed submenu reopened under the resting pointer")
	}
	tt.MoveTo(ui.Point{X: 5, Y: 5})
	tt.Frame()
	row, ok := tt.Find("More Tools")
	if !ok {
		t.Fatal("the submenu's row is not shown")
	}
	tt.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
	tt.Frame()
	if !sub.Peek() {
		t.Fatal("a fresh hover did not reopen the submenu")
	}
}
