package navigationmenu

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestOnePanelAtATime(t *testing.T) {
	docs, api := ui.NewSignal(false), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			Menu([]Item{
				{Label: "Docs", Open: docs, Panel: func() {
					Link(nil, "Getting Started", "Install and run it.")
				}},
				{Label: "API", Open: api, Panel: func() {
					Link(nil, "Reference", "Every type.")
				}},
				{Label: "Blog"},
			})
		})
	}, 560, 300)
	if err := tt.Click("Docs"); err != nil {
		t.Fatal(err)
	}
	if !docs.Get() || api.Get() {
		t.Fatalf("Docs opened=%v, API opened=%v; want only Docs", docs.Get(), api.Get())
	}
	if !tt.HasText("Getting Started") {
		t.Fatal("the Docs panel is not shown")
	}
	if err := tt.Click("Getting Started"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("API"); err != nil {
		t.Fatal(err)
	}
	if docs.Get() || !api.Get() {
		t.Fatalf("after choosing API: Docs opened=%v, API opened=%v", docs.Get(), api.Get())
	}
	if tt.HasText("Getting Started") {
		t.Error("the Docs panel stayed after the API one opened")
	}
}

func TestLinkReportsClick(t *testing.T) {
	docs := ui.NewSignal(false)
	got := -1
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			Menu([]Item{
				{Label: "Docs", Open: docs, Panel: func() {
					Link(nil, "Getting Started", "")
				}},
				{Label: "Blog", OnClick: func() { got = 1 }},
			})
		})
	}, 560, 300)
	if err := tt.Click("Blog"); err != nil {
		t.Fatal(err)
	}
	if got != 1 {
		t.Errorf("clicking Blog reported %d, want 1", got)
	}
	if docs.Get() {
		t.Error("a plain entry opened a panel")
	}
}

func TestPanelLink(t *testing.T) {
	clicked := ""
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(280), s.Height(s.Fill), s.Padding(16)).Children(func() {
			Link(nil, "Getting Started", "Install and run it.").OnClick(func() {
				clicked = "start"
			})
			Link(nil, "Components", "Every piece.").OnClick(func() {
				clicked = "components"
			})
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

func TestNovaMenuMetrics(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			Menu([]Item{{Label: "Menu", Open: open, Panel: func() {
				ui.Column().Style(s.Width(200)).Children(func() {
					Link(nil, "Entry", "Description")
				})
			}}})
		})
	}, 600, 400)
	trigger, ok := tt.AccessByRole(ui.RoleButton, "Menu")
	if !ok || trigger.Bounds.H != 36 {
		t.Fatalf("trigger height = %v, want 36", trigger.Bounds.H)
	}
	if err := tt.Click("Menu"); err != nil {
		t.Fatal(err)
	}
	popup, ok := tt.AccessByRole(ui.RolePopup, "")
	if !ok || popup.Bounds.W != 208 {
		t.Fatalf("popup width = %v, want 208 (content + padding, no border)", popup.Bounds.W)
	}
	title, ok := tt.Find("Entry")
	if !ok || title.X != popup.Bounds.X+12 {
		t.Fatalf("link inset = %v, want 12", title.X-popup.Bounds.X)
	}
}
