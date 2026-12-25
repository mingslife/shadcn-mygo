package command

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func palette(s *State) {
	Command(s, Props{Placeholder: "Type a command...", Width: 320}, func() {
		Group("Suggestions", func() {
			Item("Calendar", ItemProps{})
			Item("Search Emoji", ItemProps{})
			Item("Calculator", ItemProps{Disabled: true})
		})
		Separator()
		Group("Settings", func() {
			Item("Profile", ItemProps{Shortcut: "⌘P"})
		})
	})
}

func TestItemClickIsChosen(t *testing.T) {
	s := NewState()
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() { palette(s) })
	}, 420, 300)
	if err := tt.Click("Search Emoji"); err != nil {
		t.Fatal(err)
	}
	if s.Chosen.Peek() != 1 {
		t.Errorf("chosen = %d, want 1", s.Chosen.Peek())
	}
}

// The arrow keys walk the enabled items across groups, skipping disabled
// ones, and Enter chooses the highlight.
func TestArrowKeysWalk(t *testing.T) {
	s := NewState()
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() { palette(s) })
	}, 420, 300)
	// The first item starts highlighted, as cmdk selects it.
	tt.Frame()
	if s.Highlighted.Peek() != 0 {
		t.Fatalf("highlight = %d, want the first item", s.Highlighted.Peek())
	}
	// Focus the field, then walk: Down skips the disabled Calculator.
	if err := tt.Click("Type a command..."); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown) // Search Emoji
	tt.Key(0, ui.KeyDown) // Profile (Calculator disabled)
	if s.Highlighted.Peek() != 3 {
		t.Fatalf("highlight = %d, want Profile (3)", s.Highlighted.Peek())
	}
	tt.Key(0, ui.KeyDown) // wraps to Calendar
	if s.Highlighted.Peek() != 0 {
		t.Fatalf("highlight = %d, want wrap to 0", s.Highlighted.Peek())
	}
	tt.Key(0, ui.KeyUp) // back to Profile
	if s.Highlighted.Peek() != 3 {
		t.Fatalf("highlight = %d, want 3 on the way up", s.Highlighted.Peek())
	}
	tt.Key(0, ui.KeyEnter)
	if s.Chosen.Peek() != 3 {
		t.Fatalf("chosen = %d, want Profile", s.Chosen.Peek())
	}
}

// Typing filters the items and re-highlights the first match; a query with
// no match shows the empty note.
func TestQueryFilters(t *testing.T) {
	s := NewState()
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			Command(s, Props{Placeholder: "Type a command...", Width: 320}, func() {
				Group("Suggestions", func() {
					Item("Calendar", ItemProps{})
					Item("Search Emoji", ItemProps{})
				})
				Empty("No results found.")
			})
		})
	}, 420, 300)
	if err := tt.Click("Type a command..."); err != nil {
		t.Fatal(err)
	}
	tt.Type("emoji")
	if s.Highlighted.Peek() != 1 {
		t.Fatalf("highlight = %d, want the first match (1)", s.Highlighted.Peek())
	}
	if tt.HasText("Calendar") {
		t.Error("Calendar listed though it does not match")
	}
	tt.Type("zzz")
	if s.Highlighted.Peek() != -1 {
		t.Fatalf("highlight = %d, want none", s.Highlighted.Peek())
	}
	if !tt.HasText("No results found.") {
		t.Error("the empty note is not shown")
	}
}
