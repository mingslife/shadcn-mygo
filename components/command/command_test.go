package command

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func palette(c *ui.Context, s *State) {
	Command(c, s, Props{Placeholder: "Type a command...", Width: 320}, func() {
		Group(c, "Suggestions", func() {
			Item(c, "Calendar", ItemProps{})
			Item(c, "Search Emoji", ItemProps{})
			Item(c, "Calculator", ItemProps{Disabled: true})
		})
		Separator(c)
		Group(c, "Settings", func() {
			Item(c, "Profile", ItemProps{Shortcut: "⌘P"})
		})
	})
}

func TestItemClickIsChosen(t *testing.T) {
	s := &State{Highlighted: -1, Chosen: -1}
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() { palette(c, s) })
	}, 420, 300)
	if err := tt.Click("Search Emoji"); err != nil {
		t.Fatal(err)
	}
	if s.Chosen != 1 {
		t.Errorf("chosen = %d, want 1", s.Chosen)
	}
}

// The arrow keys walk the enabled items across groups, skipping disabled
// ones, and Enter chooses the highlight.
func TestArrowKeysWalk(t *testing.T) {
	s := &State{Highlighted: -1, Chosen: -1}
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() { palette(c, s) })
	}, 420, 300)
	// The first item starts highlighted, as cmdk selects it.
	tt.Frame()
	if s.Highlighted != 0 {
		t.Fatalf("highlight = %d, want the first item", s.Highlighted)
	}
	// Focus the field, then walk: Down skips the disabled Calculator.
	if err := tt.Click("Type a command..."); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown) // Search Emoji
	tt.Key(0, ui.KeyDown) // Profile (Calculator disabled)
	if s.Highlighted != 3 {
		t.Fatalf("highlight = %d, want Profile (3)", s.Highlighted)
	}
	tt.Key(0, ui.KeyDown) // wraps to Calendar
	if s.Highlighted != 0 {
		t.Fatalf("highlight = %d, want wrap to 0", s.Highlighted)
	}
	tt.Key(0, ui.KeyUp) // back to Profile
	if s.Highlighted != 3 {
		t.Fatalf("highlight = %d, want 3 on the way up", s.Highlighted)
	}
	tt.Key(0, ui.KeyEnter)
	if s.Chosen != 3 {
		t.Fatalf("chosen = %d, want Profile", s.Chosen)
	}
}

// Typing filters the items and re-highlights the first match; a query with
// no match shows the empty note.
func TestQueryFilters(t *testing.T) {
	s := &State{Highlighted: -1, Chosen: -1}
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			Command(c, s, Props{Placeholder: "Type a command...", Width: 320}, func() {
				Group(c, "Suggestions", func() {
					Item(c, "Calendar", ItemProps{})
					Item(c, "Search Emoji", ItemProps{})
				})
				Empty(c, "No results found.")
			})
		})
	}, 420, 300)
	if err := tt.Click("Type a command..."); err != nil {
		t.Fatal(err)
	}
	tt.Type("emoji")
	if s.Highlighted != 1 {
		t.Fatalf("highlight = %d, want the first match (1)", s.Highlighted)
	}
	if tt.HasText("Calendar") {
		t.Error("Calendar listed though it does not match")
	}
	tt.Type("zzz")
	if s.Highlighted != -1 {
		t.Fatalf("highlight = %d, want none", s.Highlighted)
	}
	if !tt.HasText("No results found.") {
		t.Error("the empty note is not shown")
	}
}
