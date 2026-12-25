package menubar

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestHoverSwitches(t *testing.T) {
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
					Item("Undo", ItemProps{Shortcut: "⌘Z"}).OnClick(func() {
						edit.Set(false)
					})
				}},
			})
		})
	}, 500, 300)
	hover := func(label string) {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("no %q trigger", label)
		}
		tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	}
	hover("Edit")
	if file.Get() || edit.Get() {
		t.Fatal("hovering with nothing open opened a menu")
	}
	if err := tt.Click("File"); err != nil {
		t.Fatal(err)
	}
	hover("Edit")
	if file.Get() || !edit.Get() {
		t.Fatalf("after hovering Edit: file=%v edit=%v; want only Edit", file.Get(), edit.Get())
	}
	if !tt.HasText("Undo") || tt.HasText("New Tab") {
		t.Error("the Edit menu did not replace the File one")
	}
	if err := tt.Click("Edit"); err != nil {
		t.Fatal(err)
	}
	if edit.Get() {
		t.Fatal("clicking the open title left it open")
	}
}
