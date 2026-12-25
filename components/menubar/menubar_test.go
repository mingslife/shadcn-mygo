package menubar

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Opening one menu closes the others: a menu bar shows one at a time.
func TestOneMenuAtATime(t *testing.T) {
	file, edit := ui.NewSignal(false), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			Bar([]Menu{
				{Title: "File", Open: file, Content: func() {
					// A chosen item closes the menu, as shadcn's does.
					Item("New Tab", ItemProps{Shortcut: "⌘T"}).OnClick(func() {
						file.Set(false)
					})
				}},
				{Title: "Edit", Open: edit, Content: func() {
					Item("Undo", ItemProps{Shortcut: "⌘Z"})
				}},
			})
		})
	}, 480, 260)
	if err := tt.Click("File"); err != nil {
		t.Fatal(err)
	}
	if !file.Peek() || edit.Peek() {
		t.Fatalf("File opened=%v, Edit opened=%v; want only File", file.Peek(), edit.Peek())
	}
	if !tt.HasText("New Tab") || tt.HasText("Undo") {
		t.Error("the File menu's items are not the ones shown")
	}
	if err := tt.Click("New Tab"); err != nil {
		t.Fatal(err)
	}
	if file.Peek() {
		t.Error("choosing an item closed nothing")
	}
}

// A menu of the bar opens below its title and closes on a second click.
func TestToggles(t *testing.T) {
	file := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			Bar([]Menu{
				{Title: "File", Open: file, Content: func() {
					Item("New Tab", ItemProps{})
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
	if file.Peek() {
		t.Error("a second click on the title did not close the menu")
	}
}

// The menubar's check sits before its label, in the indent, as
// MenubarCheckboxItem; a plain item's label starts at the row's padding.
func TestLeadingCheck(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			Bar([]Menu{{Title: "View", Open: open, Content: func() {
				CheckItem("Full URLs", true)
				Item("Reload", ItemProps{Inset: true})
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
	open := ui.NewSignal(true)
	picked := ui.NewSignal("")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			Bar([]Menu{{Title: "Profiles", Open: open, Content: func() {
				for _, p := range []string{"Andy", "Benoit"} {
					name := p
					RadioItem(name, func() bool { return picked.Get() == name }, ItemProps{}).OnClick(func() {
						picked.Set(name)
					})
				}
			}}})
		})
	}, 400, 300)
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	if err := tt.Click("Andy"); err != nil {
		t.Fatal(err)
	}
	if picked.Peek() != "Andy" {
		t.Fatalf("picked=%q", picked.Peek())
	}
}
