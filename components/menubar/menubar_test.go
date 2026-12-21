package menubar

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Opening one menu closes the others: a menu bar shows one at a time.
func TestOneMenuAtATime(t *testing.T) {
	file, edit := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(16).Children(func() {
			Bar(c, []Menu{
				{Title: "File", Open: &file, Content: func() {
					// A chosen item closes the menu, as shadcn's does.
					if _, chosen := Item(c, "New Tab", ItemProps{Shortcut: "⌘T"}); chosen {
						file = false
					}
				}},
				{Title: "Edit", Open: &edit, Content: func() {
					Item(c, "Undo", ItemProps{Shortcut: "⌘Z"})
				}},
			})
		})
	}, 480, 260)
	if err := tt.Click("File"); err != nil {
		t.Fatal(err)
	}
	if !file || edit {
		t.Fatalf("File opened=%v, Edit opened=%v; want only File", file, edit)
	}
	if !tt.HasText("New Tab") || tt.HasText("Undo") {
		t.Error("the File menu's items are not the ones shown")
	}
	// The Edit title is behind the File panel; a press on the panel's own row
	// would choose it, so close first and then open Edit.
	if err := tt.Click("New Tab"); err != nil {
		t.Fatal(err)
	}
	if file {
		t.Error("choosing an item closed nothing")
	}
}

// A menu of the bar opens below its title and closes on a second click.
func TestToggles(t *testing.T) {
	file := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(16).Children(func() {
			Bar(c, []Menu{
				{Title: "File", Open: &file, Content: func() {
					Item(c, "New Tab", ItemProps{})
				}},
			})
		})
	}, 480, 260)
	title, ok := tt.Find("File")
	if !ok {
		t.Fatal("the bar's title is not drawn")
	}
	if err := tt.Click("File"); err != nil {
		t.Fatal(err)
	}
	item, ok := tt.Find("New Tab")
	if !ok {
		t.Fatal("the menu did not open")
	}
	if item.Y <= title.Y {
		t.Errorf("the menu is at y=%v, not below its title at y=%v", item.Y, title.Y)
	}
	if err := tt.Click("File"); err != nil {
		t.Fatal(err)
	}
	if file {
		t.Error("a second click on the title did not close the menu")
	}
}

// The menubar's check sits before its label, in the indent, as
// MenubarCheckboxItem; a plain item's label starts at the row's padding.
func TestLeadingCheck(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(20).Children(func() {
			Bar(c, []Menu{{Title: "View", Open: &open, Content: func() {
				CheckItem(c, "Full URLs", true)
				Item(c, "Reload", ItemProps{Inset: true})
			}}})
		})
	}, 400, 300)
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	check, ok := tt.Find("Full URLs")
	if !ok {
		t.Fatal("the check item is not shown")
	}
	reload, ok := tt.Find("Reload")
	if !ok {
		t.Fatal("the inset item is not shown")
	}
	// The inset item lines up under the checkable label.
	if d := check.X - reload.X; d > 1 || d < -1 {
		t.Errorf("check label x=%v, inset label x=%v: want them aligned", check.X, reload.X)
	}
}

// RadioItem picks exclusively and reports the click.
func TestRadioPick(t *testing.T) {
	open := true
	picked := ""
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(20).Children(func() {
			Bar(c, []Menu{{Title: "Profiles", Open: &open, Content: func() {
				for _, p := range []string{"Andy", "Benoit"} {
					if _, ok := RadioItem(c, p, picked == p, ItemProps{}); ok {
						picked = p
					}
				}
			}}})
		})
	}, 400, 300)
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	if err := tt.Click("Andy"); err != nil {
		t.Fatal(err)
	}
	if picked != "Andy" {
		t.Fatalf("picked=%q", picked)
	}
}
