package navigationmenu

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// An entry with a panel opens it below the bar, and a second entry closes the
// first: a navigation menu shows one panel at a time.
func TestOnePanelAtATime(t *testing.T) {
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
	if err := tt.Click("Docs"); err != nil {
		t.Fatal(err)
	}
	if !docs || api {
		t.Fatalf("Docs opened=%v, API opened=%v; want only Docs", docs, api)
	}
	if !tt.HasText("Getting Started") {
		t.Fatal("the Docs panel is not shown")
	}
	// The panel covers the bar's APIB entry, so close it first.
	if err := tt.Click("Getting Started"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("API"); err != nil {
		t.Fatal(err)
	}
	if docs || !api {
		t.Fatalf("after choosing API: Docs opened=%v, API opened=%v", docs, api)
	}
	if tt.HasText("Getting Started") {
		t.Error("the Docs panel stayed after the API one opened")
	}
}

func TestKeyboardAndImplicitState(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(16).Children(func() {
			Menu(c, []Item{
				{Label: "First", Panel: func() { Link(c, nil, "First link", "") }},
				{Label: "Second", Panel: func() { Link(c, nil, "Second link", "") }},
			})
		})
	}, 560, 300)
	tt.Move(500, 250)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if !tt.HasText("First link") {
		t.Fatal("keyboard-opened panel did not remain open")
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("First link") {
		t.Fatal("Escape did not close the panel")
	}
	if err := tt.Click("Second"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Second link") || tt.HasText("First link") {
		t.Fatal("implicit open state did not switch panels")
	}
}

// A plain entry reports its click instead of opening a panel.
func TestLinkReportsClick(t *testing.T) {
	docs := false
	got := -1
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(16).Children(func() {
			if _, chosen := Menu(c, []Item{
				{Label: "Docs", Open: &docs, Panel: func() {
					Link(c, nil, "Getting Started", "")
				}},
				{Label: "Blog"},
			}); chosen >= 0 {
				got = chosen
			}
		})
	}, 560, 300)
	if err := tt.Click("Blog"); err != nil {
		t.Fatal(err)
	}
	if got != 1 {
		t.Errorf("clicking Blog reported %d, want 1", got)
	}
	if docs {
		t.Error("a plain entry opened a panel")
	}
}

// A panel's link is a row of an icon, a title and a muted line, and reports
// which one was clicked.
func TestPanelLink(t *testing.T) {
	clicked := ""
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(16).Width(280).Children(func() {
			if _, ok := Link(c, nil, "Getting Started", "Install and run it."); ok {
				clicked = "start"
			}
			if _, ok := Link(c, nil, "Components", "Every piece."); ok {
				clicked = "components"
			}
		})
	}, 360, 240)
	title, ok := tt.Find("Components")
	if !ok {
		t.Fatal("the link's title is not drawn")
	}
	desc, ok := tt.Find("Every piece.")
	if !ok {
		t.Fatal("the link's description is not drawn")
	}
	if desc.Y <= title.Y {
		t.Errorf("the description is at y=%v, not below the title at y=%v", desc.Y, title.Y)
	}
	if err := tt.Click("Components"); err != nil {
		t.Fatal(err)
	}
	if clicked != "components" {
		t.Errorf("clicking the second link reported %q", clicked)
	}
}
