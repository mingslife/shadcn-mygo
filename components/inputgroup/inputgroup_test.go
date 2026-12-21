package inputgroup

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestGroupHoldsInput(t *testing.T) {
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(30)).Children(func() {
			InputGroup(value, Props{
				Width:       280,
				Placeholder: "Search...",
				Start:       func() { Text("$") },
				End:         func() { Text("USD") },
			})
		})
	}, 360, 200)
	if err := tt.Click(""); err != nil {
		// Clicking a placeholder by name can miss; focus the field by Tab.
		tt.Key(0, ui.KeyTab)
	}
	tt.Type("42")
	tt.Advance(100 * time.Millisecond)
	if value.Get() != "42" {
		t.Errorf("value = %q, want 42 (input inside the group must take typing)", value.Get())
	}
}
