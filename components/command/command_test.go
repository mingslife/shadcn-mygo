package command

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestItemClickIsChosen(t *testing.T) {
	state := NewState()
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			Command(state, Props{Placeholder: "Type a command...", Width: 320}, func() {
				Group("Suggestions", func() {
					Item(state, 0, "Calendar", nil)
					Item(state, 1, "Search Emoji", nil)
				})
			})
		})
	}, 420, 300)
	if err := tt.Click("Search Emoji"); err != nil {
		t.Fatal(err)
	}
	if state.Chosen.Get() != 1 {
		t.Errorf("chosen = %d, want 1", state.Chosen.Get())
	}
}
