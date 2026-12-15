package dropdownmenu

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// A submenu opens on hover and shows its items to the right of its row.
func TestSubMenuHover(t *testing.T) {
	open, sub := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			Menu(c, ui.Button(c, "Open"), &open, Props{Width: 200}, func() {
				Item(c, "Back", ItemProps{Shortcut: "⌘["})
				SubMenu(c, "More Tools", &sub, func() {
					Item(c, "Save Page…", ItemProps{Shortcut: "⌘S"})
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
	tt.Move(row.X+row.W/2, row.Y+row.H/2)
	tt.Frame()
	if !sub {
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
	open, sub := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			Menu(c, ui.Button(c, "Open"), &open, Props{Width: 200}, func() {
				SubMenu(c, "More Tools", &sub, func() {
					Item(c, "Save Page…", ItemProps{})
				})
			})
		})
	}, 720, 360)
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("More Tools"); err != nil {
		t.Fatal(err)
	}
	if !sub {
		t.Fatal("clicking the row did not open the submenu")
	}
	if _, ok := tt.Find("Save Page…"); !ok {
		t.Fatal("the submenu's items are not shown")
	}
}
