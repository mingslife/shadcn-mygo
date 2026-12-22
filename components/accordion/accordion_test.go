package accordion

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestTriggerOpensSection(t *testing.T) {
	first, second := ui.NewSignal(true), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			Accordion([]Item{
				{Title: "Product Information", Open: first},
				{Title: "Shipping Details", Open: second},
			}, func(i int) {
				if i == 0 {
					ui.Text("Our flagship product.")
				} else {
					ui.Text("Ships in 3-5 days.")
				}
			})
		})
	}, 480, 400)
	if err := tt.Click("Shipping Details"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	if !second.Get() {
		t.Error("clicking the second trigger did not open it")
	}
	// Both may stay open (shadcn's type="multiple"): the first keeps its flag.
	if !first.Get() {
		t.Error("opening one section closed another the caller left open")
	}
}

func TestSingleOpensOneAtATime(t *testing.T) {
	first, second := ui.NewSignal(true), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			Single([]Item{
				{Title: "Product Information", Open: first},
				{Title: "Shipping Details", Open: second},
			}, func(i int) {
				if i == 0 {
					ui.Text("Our flagship product.")
				} else {
					ui.Text("Ships in 3-5 days.")
				}
			})
		})
	}, 480, 400)
	if err := tt.Click("Shipping Details"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	if !second.Get() {
		t.Error("clicking the second trigger did not open it")
	}
	if first.Get() {
		t.Error("opening one section did not close the other")
	}
	// Clicking the open one collapses it; none stays open (collapsible).
	if err := tt.Click("Shipping Details"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	if second.Get() {
		t.Error("clicking the open trigger did not close it")
	}
}
