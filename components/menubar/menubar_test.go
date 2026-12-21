package menubar

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestOneMenuAtATime(t *testing.T) {
	file, edit := ui.NewSignal(false), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			Bar([]Menu{
				{Title: "File", Open: file, Content: func() {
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
	if !file.Get() || edit.Get() {
		t.Fatalf("File opened=%v, Edit opened=%v; want only File", file.Get(), edit.Get())
	}
	if !tt.HasText("New Tab") || tt.HasText("Undo") {
		t.Error("the File menu's items are not the ones shown")
	}
	if err := tt.Click("New Tab"); err != nil {
		t.Fatal(err)
	}
	if file.Get() {
		t.Error("choosing an item closed nothing")
	}
}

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
	if file.Get() {
		t.Error("a second click on the title did not close the menu")
	}
}
