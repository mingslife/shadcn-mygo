package accordion

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestTriggerOpensSection(t *testing.T) {
	first, second := true, false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(20).Children(func() {
			Accordion(c, []Item{
				{Title: "Product Information", Open: &first},
				{Title: "Shipping Details", Open: &second},
			}, func(i int) {
				if i == 0 {
					ui.Text(c, "Our flagship product.")
				} else {
					ui.Text(c, "Ships in 3-5 days.")
				}
			})
		})
	}, 480, 400)
	if err := tt.Click("Shipping Details"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	if !second {
		t.Error("clicking the second trigger did not open it")
	}
	// Both may stay open (shadcn's type="multiple"): the first keeps its flag.
	if !first {
		t.Error("opening one section closed another the caller left open")
	}
}

func TestSingleOpensOneAtATime(t *testing.T) {
	first, second := true, false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(20).Children(func() {
			Single(c, []Item{
				{Title: "Product Information", Open: &first},
				{Title: "Shipping Details", Open: &second},
			}, func(i int) {
				if i == 0 {
					ui.Text(c, "Our flagship product.")
				} else {
					ui.Text(c, "Ships in 3-5 days.")
				}
			})
		})
	}, 480, 400)
	if err := tt.Click("Shipping Details"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	if !second {
		t.Error("clicking the second trigger did not open it")
	}
	if first {
		t.Error("opening one section did not close the other")
	}
	// Clicking the open one collapses it; none stays open (collapsible).
	if err := tt.Click("Shipping Details"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	if second {
		t.Error("clicking the open trigger did not close it")
	}
}
