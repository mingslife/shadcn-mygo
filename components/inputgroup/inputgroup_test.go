package inputgroup

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestGroupHoldsInput(t *testing.T) {
	value := ""
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(30).Children(func() {
			InputGroup(c, &value, Props{
				Width:       280,
				Placeholder: "Search...",
				Start:       func() { Text(c, "$") },
				End:         func() { Text(c, "USD") },
			})
		})
	}, 360, 200)
	if err := tt.Click(""); err != nil {
		// Clicking a placeholder by name can miss; focus the field by Tab.
		tt.Key(0, ui.KeyTab)
	}
	tt.Type("42")
	tt.Advance(100 * time.Millisecond)
	if value != "42" {
		t.Errorf("value = %q, want 42 (input inside the group must take typing)", value)
	}
}
