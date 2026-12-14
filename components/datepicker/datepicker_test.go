package datepicker

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Popover toggles the flag on the trigger's click, so the picker must not
// toggle it too: a double toggle closes the calendar on the press that opens it.
func TestClickOpensCalendar(t *testing.T) {
	var open bool
	var date time.Time
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		Picker(c, &date, &open, Props{Placeholder: "Pick a date", Title: "Date"})
	}, 800, 640)
	if err := tt.Click("Pick a date"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !open {
		t.Fatal("calendar did not open")
	}
}
