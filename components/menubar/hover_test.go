package menubar

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// While a menu shows, the pointer over another title opens that one without a
// click, as a menu bar follows the pointer across its titles.
func TestHoverSwitches(t *testing.T) {
	file, edit := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(16).Children(func() {
			Bar(c, []Menu{
				{Title: "File", Open: &file, Content: func() {
					if _, chosen := Item(c, "New Tab", ItemProps{Shortcut: "⌘T"}); chosen {
						file = false
					}
				}},
				{Title: "Edit", Open: &edit, Content: func() {
					if _, chosen := Item(c, "Undo", ItemProps{Shortcut: "⌘Z"}); chosen {
						edit = false
					}
				}},
			})
		})
	}, 500, 300)
	// No Frame after Move: the bar must ask for the rebuild itself, or the
	// menu built before the flip lingers while the pointer rests.
	hover := func(label string) {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("no %q trigger", label)
		}
		tt.Move(r.X+r.W/2, r.Y+r.H/2)
	}
	// Nothing open: hovering does not open.
	hover("Edit")
	if file || edit {
		t.Fatal("hovering with nothing open opened a menu")
	}
	if err := tt.Click("File"); err != nil {
		t.Fatal(err)
	}
	hover("Edit")
	if file || !edit {
		t.Fatalf("after hovering Edit: file=%v edit=%v; want only Edit", file, edit)
	}
	if !tt.HasText("Undo") || tt.HasText("New Tab") {
		t.Error("the Edit menu did not replace the File one")
	}
	// Clicking the hovered-open title closes it, rather than the release
	// toggling shut what the press's hover opened.
	if err := tt.Click("Edit"); err != nil {
		t.Fatal(err)
	}
	if edit {
		t.Fatal("clicking the open title left it open")
	}
}
