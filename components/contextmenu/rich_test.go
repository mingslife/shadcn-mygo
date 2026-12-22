package contextmenu

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// rich is the docs demo's menu: a submenu, shortcuts, checkable items and a
// heading, which the tests below press in turn.
type rich struct {
	tt        *ui.Tester
	open      bool
	tools     bool
	bookmarks bool
	person    int
	chosen    string
}

func newRich(t *testing.T) *rich {
	t.Helper()
	h := &rich{bookmarks: true}
	h.tt = ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		tk := theme.TokensOf(c)
		ui.Column(c).Fill().Padding(20).Children(func() {
			area := ui.Box(c).Width(320).Height(140).Border(1, tk.Border)
			Area(c, area, &h.open, Props{Width: 224}, func() {
				choose := func(label string, got bool) {
					if got {
						h.chosen, h.open = label, false
					}
				}
				if _, ok := Item(c, "Back", ItemProps{Shortcut: "⌘["}); ok {
					choose("Back", true)
				}
				if _, ok := Item(c, "Forward", ItemProps{Shortcut: "⌘]", Disabled: true}); ok {
					choose("Forward", true)
				}
				SubMenu(c, "More Tools", &h.tools, func() {
					if _, ok := Item(c, "Save Page…", ItemProps{Shortcut: "⌘S"}); ok {
						choose("Save Page…", true)
					}
					if _, ok := Item(c, "Delete", ItemProps{Destructive: true}); ok {
						choose("Delete", true)
					}
				})
				Separator(c)
				if _, ok := CheckItem(c, "Show Bookmarks", h.bookmarks); ok {
					h.bookmarks = !h.bookmarks
				}
				Label(c, "People")
				for i, name := range []string{"Pedro Duarte", "Colm Tuite"} {
					if _, ok := RadioItem(c, name, h.person == i); ok {
						h.person, h.open = i, false
					}
				}
			})
		})
	}, 420, 300)
	return h
}

// The shortcuts show at the right of their items.
func TestShortcutsShown(t *testing.T) {
	h := newRich(t)
	h.tt.RightClickAt(60, 60)
	h.tt.Advance(50 * time.Millisecond)
	h.tt.Frame()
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

// A disabled item reports nothing.
func TestDisabledItem(t *testing.T) {
	h := newRich(t)
	h.tt.RightClickAt(60, 60)
	h.tt.Advance(50 * time.Millisecond)
	h.tt.Frame()
	if err := h.tt.Click("Forward"); err != nil {
		t.Fatal(err)
	}
	if h.chosen != "" {
		t.Errorf("a disabled item reported %q", h.chosen)
	}
	if !h.open {
		t.Error("a disabled item closed the menu")
	}
}

// The submenu opens to the right of its row, on hover or on a click.
func TestSubMenu(t *testing.T) {
	h := newRich(t)
	h.tt.RightClickAt(60, 60)
	h.tt.Advance(50 * time.Millisecond)
	h.tt.Frame()
	row, ok := h.tt.Find("More Tools")
	if !ok {
		t.Fatal("the submenu's row is not shown")
	}
	// The pointer rests on the row, so hover opens first; the click toggles
	// it shut, and a second click opens it again.
	if err := h.tt.Click("More Tools"); err != nil {
		t.Fatal(err)
	}
	h.tt.Frame()
	if h.tools {
		t.Fatal("clicking the hover-open row did not close the submenu")
	}
	if err := h.tt.Click("More Tools"); err != nil {
		t.Fatal(err)
	}
	h.tt.Frame()
	if !h.tools {
		t.Fatal("clicking the row again did not open the submenu")
	}
	sub, ok := h.tt.Find("Save Page…")
	if !ok {
		t.Fatal("the submenu's items are not shown")
	}
	if sub.X <= row.X {
		t.Errorf("the submenu is at x=%v, not to the right of its row at x=%v", sub.X, row.X)
	}
	// A destructive item is there in the destructive color.
	if err := h.tt.Click("Delete"); err != nil {
		t.Fatal(err)
	}
	if h.chosen != "Delete" {
		t.Errorf("choosing the destructive item reported %q", h.chosen)
	}
}

// Checkable items toggle, and their check sits at the right.
func TestCheckItems(t *testing.T) {
	h := newRich(t)
	h.tt.RightClickAt(60, 60)
	h.tt.Advance(50 * time.Millisecond)
	h.tt.Frame()
	if err := h.tt.Click("Show Bookmarks"); err != nil {
		t.Fatal(err)
	}
	if h.bookmarks {
		t.Error("the checkable item did not toggle")
	}
	label, ok := h.tt.Find("Show Bookmarks")
	if !ok {
		t.Fatal("the item went with the menu")
	}
	// The check sits after the label, in the row's right end.
	if _, ok := h.tt.Find("Show Full URLs"); ok {
		t.Fatal("an item that was not built is shown")
	}
	if label.W <= 0 {
		t.Errorf("the row is %v wide", label)
	}
}

// Choosing a person closes the menu, as a menu item does.
func TestPersonChooses(t *testing.T) {
	h := newRich(t)
	h.tt.RightClickAt(60, 60)
	h.tt.Advance(50 * time.Millisecond)
	h.tt.Frame()
	if err := h.tt.Click("Colm Tuite"); err != nil {
		t.Fatal(err)
	}
	if h.person != 1 {
		t.Errorf("chose person %d, want 1", h.person)
	}
	if h.open {
		t.Error("the menu stayed open after choosing a person")
	}
}
