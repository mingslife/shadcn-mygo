package datepicker

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestClickOpensCalendar(t *testing.T) {
	open := ui.NewSignal(false)
	date := ui.NewSignal(time.Time{})
	tt := ui.NewTester(func() {
		theme.Apply()
		Picker(date, open, Props{Placeholder: "Pick a date", Title: "Date"})
	}, 800, 640)
	if err := tt.Click("Pick a date"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !open.Get() {
		t.Fatal("calendar did not open")
	}
}
