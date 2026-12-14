package command

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestItemClickIsChosen(t *testing.T) {
	state := &State{Highlighted: -1, Chosen: -1}
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			Command(c, state, Props{Placeholder: "Type a command...", Width: 320}, func() {
				Group(c, "Suggestions", func() {
					Item(c, state, 0, "Calendar", nil)
					Item(c, state, 1, "Search Emoji", nil)
				})
			})
		})
	}, 420, 300)
	if err := tt.Click("Search Emoji"); err != nil {
		t.Fatal(err)
	}
	if state.Chosen != 1 {
		t.Errorf("chosen = %d, want 1", state.Chosen)
	}
}
