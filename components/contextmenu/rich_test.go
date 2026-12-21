package contextmenu

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type rich struct {
	tt        *ui.Tester
	open      *ui.Signal[bool]
	tools     *ui.Signal[bool]
	bookmarks *ui.Signal[bool]
	person    *ui.Signal[int]
	chosen    string
}

func newRich(t *testing.T) *rich {
	t.Helper()
	h := &rich{
		open:      ui.NewSignal(false),
		tools:     ui.NewSignal(false),
		bookmarks: ui.NewSignal(true),
		person:    ui.NewSignal(0),
	}
	h.tt = ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			area := ui.Box().Style(
				s.Width(320), s.Height(140), s.BorderWidth(1),
				s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
			)
			Area(area, h.open, Props{Width: 224}, func() {
				choose := func(label string) {
					h.chosen = label
					h.open.Set(false)
				}
				Item("Back", ItemProps{Shortcut: "⌘["}).OnClick(func() { choose("Back") })
				Item("Forward", ItemProps{Shortcut: "⌘]", Disabled: true}).OnClick(func() { choose("Forward") })
				SubMenu("More Tools", h.tools, func() {
					Item("Save Page…", ItemProps{Shortcut: "⌘S"}).OnClick(func() { choose("Save Page…") })
					Item("Delete", ItemProps{Destructive: true}).OnClick(func() { choose("Delete") })
				})
				Separator()
				CheckItem("Show Bookmarks", h.bookmarks).OnClick(func() {
					h.bookmarks.Set(!h.bookmarks.Peek())
				})
				Label("People")
				for i, name := range []string{"Pedro Duarte", "Colm Tuite"} {
					i, name := i, name
					CheckItem(name, ui.NewMemo(func() bool { return h.person.Get() == i })).OnClick(func() {
						h.person.Set(i)
						h.open.Set(false)
					})
				}
			})
		})
	}, 420, 300)
	return h
}

func TestShortcutsShown(t *testing.T) {
	h := newRich(t)
	h.tt.RightClickAt(ui.Point{X: 60, Y: 60})
	back, ok := h.tt.Find("Back")
	if !ok {
		t.Fatal("the menu did not open")
	}
	short, ok := h.tt.Find("⌘[")
	if !ok {
		t.Fatal("the item's shortcut is not shown")
	}
	if short.X <= back.X {
		t.Errorf("the shortcut is at x=%v, not to the right of the label at x=%v", short.X, back.X)
	}
}

func TestDisabledItem(t *testing.T) {
	h := newRich(t)
	h.tt.RightClickAt(ui.Point{X: 60, Y: 60})
	if err := h.tt.Click("Forward"); err != nil {
		t.Fatal(err)
	}
	if h.chosen != "" {
		t.Errorf("a disabled item reported %q", h.chosen)
	}
	if !h.open.Get() {
		t.Error("a disabled item closed the menu")
	}
}

func TestSubMenu(t *testing.T) {
	h := newRich(t)
	h.tt.RightClickAt(ui.Point{X: 60, Y: 60})
	row, ok := h.tt.Find("More Tools")
	if !ok {
		t.Fatal("the submenu's row is not shown")
	}
	if err := h.tt.Click("More Tools"); err != nil {
		t.Fatal(err)
	}
	h.tt.Frame()
	if h.tools.Get() {
		t.Fatal("clicking the hover-open row did not close the submenu")
	}
	if err := h.tt.Click("More Tools"); err != nil {
		t.Fatal(err)
	}
	h.tt.Frame()
	if !h.tools.Get() {
		t.Fatal("clicking the row again did not open the submenu")
	}
	sub, ok := h.tt.Find("Save Page…")
	if !ok {
		t.Fatal("the submenu's items are not shown")
	}
	if sub.X <= row.X {
		t.Errorf("the submenu is at x=%v, not to the right of its row at x=%v", sub.X, row.X)
	}
	if err := h.tt.Click("Delete"); err != nil {
		t.Fatal(err)
	}
	if h.chosen != "Delete" {
		t.Errorf("choosing the destructive item reported %q", h.chosen)
	}
}

func TestCheckItems(t *testing.T) {
	h := newRich(t)
	h.tt.RightClickAt(ui.Point{X: 60, Y: 60})
	if err := h.tt.Click("Show Bookmarks"); err != nil {
		t.Fatal(err)
	}
	if h.bookmarks.Get() {
		t.Error("the checkable item did not toggle")
	}
	label, ok := h.tt.Find("Show Bookmarks")
	if !ok {
		t.Fatal("the item went with the menu")
	}
	if _, ok := h.tt.Find("Show Full URLs"); ok {
		t.Fatal("an item that was not built is shown")
	}
	if label.W <= 0 {
		t.Errorf("the row is %v wide", label)
	}
}

func TestPersonChooses(t *testing.T) {
	h := newRich(t)
	h.tt.RightClickAt(ui.Point{X: 60, Y: 60})
	if err := h.tt.Click("Colm Tuite"); err != nil {
		t.Fatal(err)
	}
	if h.person.Get() != 1 {
		t.Errorf("chose person %d, want 1", h.person.Get())
	}
	if h.open.Get() {
		t.Error("the menu stayed open after choosing a person")
	}
}
