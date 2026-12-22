package navigationmenu

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// While a panel shows, the pointer over another entry opens that one without
// a click, as shadcn's navigation menu follows the pointer across the bar.
func TestHoverSwitches(t *testing.T) {
	docs, api := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(16).Children(func() {
			Menu(c, []Item{
				{Label: "Docs", Open: &docs, Panel: func() {
					Link(c, nil, "Getting Started", "Install and run it.")
				}},
				{Label: "API", Open: &api, Panel: func() {
					Link(c, nil, "Reference", "Every type.")
				}},
				{Label: "Blog"},
			})
		})
	}, 560, 300)
	// No Frame after Move: the bar must ask for the rebuild itself, or the
	// panel built before the flip lingers while the pointer rests.
	hover := func(label string) {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("no %q entry", label)
		}
		tt.Move(r.X+r.W/2, r.Y+r.H/2)
	}
	// Nothing open: hovering does not open.
	hover("API")
	if docs || api {
		t.Fatal("hovering with nothing open opened a panel")
	}
	if err := tt.Click("Docs"); err != nil {
		t.Fatal(err)
	}
	hover("API")
	if docs || !api {
		t.Fatalf("after hovering API: docs=%v api=%v; want only API", docs, api)
	}
	if !tt.HasText("Reference") || tt.HasText("Getting Started") {
		t.Error("the API panel did not replace the Docs one")
	}
	// A plain entry never opens a panel.
	hover("Blog")
	if docs || !api {
		t.Fatalf("hovering a plain entry changed the panel: docs=%v api=%v", docs, api)
	}
	// Clicking the hovered-open entry closes it, rather than the release
	// toggling shut what the press's hover opened.
	if err := tt.Click("API"); err != nil {
		t.Fatal(err)
	}
	if api {
		t.Fatal("clicking the open entry left it open")
	}
	// And clicking a closed entry while another shows opens it.
	if err := tt.Click("Docs"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("API"); err != nil {
		t.Fatal(err)
	}
	if docs || !api {
		t.Fatalf("clicking API over an open Docs: docs=%v api=%v", docs, api)
	}
}

func TestHoverOpensAndCloses(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(16).Children(func() {
			Menu(c, []Item{{Label: "Docs", Open: &open, Panel: func() {
				Link(c, nil, "Introduction", "Get started")
			}}})
		})
	}, 560, 300)
	r, _ := tt.Find("Docs")
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Advance(200 * time.Millisecond)
	if !open || !tt.HasText("Introduction") {
		t.Fatal("hover did not open the panel")
	}
	// Crossing the gap should not close the panel.
	tt.Move(r.X+r.W/2, r.Y+r.H+4)
	tt.Advance(100 * time.Millisecond)
	p, _ := tt.Find("Introduction")
	tt.Move(p.X+p.W/2, p.Y+p.H/2)
	tt.Advance(400 * time.Millisecond)
	if !open {
		t.Fatal("panel closed while hovered")
	}
	tt.Move(500, 250)
	tt.Advance(300 * time.Millisecond)
	if open {
		t.Fatal("panel did not close after leaving")
	}
}

func TestEscapeDoesNotReopenHoveredTrigger(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(16).Children(func() {
			Menu(c, []Item{{Label: "Docs", Open: &open, Panel: func() {
				Link(c, nil, "Introduction", "")
			}}})
		})
	}, 560, 300)
	if err := tt.Click("Docs"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if open {
		t.Fatal("Escape closed the panel only for hover to reopen it")
	}
}
