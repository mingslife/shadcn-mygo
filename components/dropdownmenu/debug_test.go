package dropdownmenu

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Crossing from the row into the panel keeps the submenu open, and leaving
// both closes it after the grace.
func TestSubMenuPanelHoverKeepsOpen(t *testing.T) {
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
	item, ok := tt.Find("Save Page…")
	if !ok {
		t.Fatal("the submenu's items are not shown")
	}
	tt.MoveTo(ui.Point{X: item.X + item.W/2, Y: item.Y + item.H/2})
	tt.Advance(400 * time.Millisecond)
	if !sub.Peek() {
		t.Fatal("the submenu closed while the pointer rests in its panel")
	}
	tt.MoveTo(ui.Point{X: 5, Y: 5})
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if sub.Peek() {
		t.Fatal("the submenu stayed open after the pointer left both row and panel")
	}
}
