package navigationmenu

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// While a panel shows, the pointer over another entry opens that one without
// a click, as shadcn's navigation menu follows the pointer across the bar.
func TestHoverSwitches(t *testing.T) {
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
	// No Frame after Move: the bar must ask for the rebuild itself, or the
	// panel built before the flip lingers while the pointer rests.
	hover := func(label string) {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("no %q entry", label)
		}
		tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	}
	// The first hover opens after the Base UI default delay.
	hover("API")
	if docs.Get() || api.Get() {
		t.Fatal("hover opened before the delay")
	}
	tt.Advance(60 * time.Millisecond)
	if !api.Get() {
		t.Fatal("first hover did not open API")
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Advance(60 * time.Millisecond)
	if err := tt.Click("Docs"); err != nil {
		t.Fatal(err)
	}
	hover("API")
	tt.Advance(60 * time.Millisecond)
	if docs.Get() || !api.Get() {
		t.Fatalf("after hovering API: docs=%v api=%v; want only API", docs, api)
	}
	if !tt.HasText("Reference") || tt.HasText("Getting Started") {
		t.Error("the API panel did not replace the Docs one")
	}
	// A plain entry never opens a panel, and leaving closes the old one.
	hover("Blog")
	tt.Advance(60 * time.Millisecond)
	if docs.Get() || api.Get() {
		t.Fatalf("leaving the panel did not close it: docs=%v api=%v", docs.Get(), api.Get())
	}
	if err := tt.Click("API"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("API"); err != nil {
		t.Fatal(err)
	}
	if api.Get() {
		t.Fatal("clicking the open entry left it open")
	}
	// And clicking a closed entry while another shows opens it.
	if err := tt.Click("Docs"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("API"); err != nil {
		t.Fatal(err)
	}
	if docs.Get() || !api.Get() {
		t.Fatalf("clicking API over an open Docs: docs=%v api=%v", docs, api)
	}
}

func TestHoverGapAndCancellation(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			Menu([]Item{{Label: "Docs", Open: open, Panel: func() {
				Link(nil, "Entry", "")
			}}})
		})
	}, 560, 300)
	trigger, _ := tt.AccessByRole(ui.RoleButton, "Docs")
	tt.MoveTo(trigger.Bounds.Center())
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Advance(100 * time.Millisecond)
	if open.Get() {
		t.Fatal("hover opened after leaving before the delay")
	}
	tt.MoveTo(trigger.Bounds.Center())
	tt.Advance(60 * time.Millisecond)
	popup, ok := tt.AccessByRole(ui.RolePopup, "")
	if !ok {
		t.Fatal("hover did not show popup")
	}
	tt.MoveTo(ui.Point{X: trigger.Bounds.Center().X, Y: trigger.Bounds.Y + trigger.Bounds.H + 4})
	tt.MoveTo(popup.Bounds.Center())
	tt.Advance(100 * time.Millisecond)
	if !open.Get() {
		t.Fatal("crossing the gap closed the popup")
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Advance(100 * time.Millisecond)
	if open.Get() {
		t.Fatal("leaving popup did not close it")
	}
}

func TestKeyboardToggleAndEscape(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		Menu([]Item{{Label: "Docs", Open: open, Panel: func() { Link(nil, "Entry", "") }}})
	}, 560, 300)
	if err := tt.Focus("Docs"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if !open.Get() {
		t.Fatal("Enter did not open")
	}
	tt.Key(0, ui.KeyEscape)
	if open.Get() {
		t.Fatal("Escape did not close")
	}
	tt.Key(0, ui.KeySpace)
	if !open.Get() {
		t.Fatal("Space did not open")
	}
	tt.Key(0, ui.KeySpace)
	if open.Get() {
		t.Fatal("Space did not close")
	}
}
