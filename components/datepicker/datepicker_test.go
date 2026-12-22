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

func TestBrowseAndReselect(t *testing.T) {
	date := time.Date(2026, time.January, 15, 0, 0, 0, 0, time.Local)
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		Picker(c, &date, &open, Props{})
	}, 640, 480)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Advance(150 * time.Millisecond)
	}
	click("January 15, 2026")
	click("Next month")
	if !tt.HasText("February 2026") || date.Month() != time.January {
		t.Fatal("browsing should change the displayed month, not the selection")
	}
	click("16")
	if open || !tt.HasText("February 16, 2026") {
		t.Fatal("picking a day should update the trigger and close the calendar")
	}
	click("February 16, 2026")
	click("16")
	if open {
		t.Fatal("picking the same day should also close the calendar")
	}
}
