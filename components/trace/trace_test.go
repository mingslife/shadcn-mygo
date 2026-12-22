package trace

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

var dot = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/></svg>`))

// The collapsible step hides its children until clicked, then shows them.
func TestCollapsible(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(16).Children(func() {
			Trace(c, func() {
				Line(c, dot, "Retrieved documents", "120ms", Done)
				Collapsible(c, &open, dot, "Generated answer", "1.2s", Done, func() {
					Line(c, dot, "Thought for 2 seconds", "", Done)
				})
				Line(c, nil, "Failed step", "", Error)
			})
		})
	}, 480, 220)
	if !tt.HasText("Retrieved documents") || !tt.HasText("120ms") {
		t.Fatal("the plain lines are not drawn")
	}
	if tt.HasText("Thought for 2 seconds") {
		t.Fatal("the closed group shows its children")
	}
	if err := tt.Click("Generated answer"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(250 * time.Millisecond)
	if !open || !tt.HasText("Thought for 2 seconds") {
		t.Fatalf("open=%v, children shown=%v", open, tt.HasText("Thought for 2 seconds"))
	}
	if err := tt.Click("Generated answer"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(250 * time.Millisecond)
	if open || tt.HasText("Thought for 2 seconds") {
		t.Fatal("the second click did not close the group")
	}
}

func TestCollapsibleKeyboardAndAccessibility(t *testing.T) {
	for _, status := range []Status{Done, Running, Error, Pending} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			open := false
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				Trace(c, func() {
					Collapsible(c, &open, dot, "Details", "2s", status, func() {
						Line(c, dot, "Inside", "", Done)
					})
				})
			}, 360, 180)

			check := func(want bool) {
				t.Helper()
				info, ok := tt.AccessByRole(ui.RoleButton, "Details")
				if !ok || !info.Focusable || info.Expanded != want || info.Description != "2s" {
					t.Fatalf("trigger accessibility = %+v, found %v; want expanded %v", info, ok, want)
				}
				if open != want || tt.HasText("Inside") != want {
					t.Fatalf("open=%v, content=%v, want %v", open, tt.HasText("Inside"), want)
				}
			}
			check(false)
			tt.Key(0, ui.KeyTab)
			if info, _ := tt.AccessByRole(ui.RoleButton, "Details"); !info.Focused {
				t.Fatal("Tab did not focus the trigger")
			}
			tt.Key(0, ui.KeyEnter)
			tt.Advance(250 * time.Millisecond)
			check(true)
			tt.Key(0, ui.KeySpace)
			tt.Advance(250 * time.Millisecond)
			check(false)
			if err := tt.Click("Details"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(250 * time.Millisecond)
			check(true)
		})
	}
}

func TestCollapsibleAnimationAndReducedMotion(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Padding(12).Children(func() {
			Collapsible(c, &open, dot, "Details", "", Done, func() {
				ui.Box(c).Height(100).Width(100)
			})
			ui.Text(c, "After")
		})
	}, 400, 300)
	afterY := func() float32 {
		t.Helper()
		b, ok := tt.Find("After")
		if !ok {
			t.Fatal("following text not found")
		}
		return b.Y
	}
	closedY := afterY()
	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	info, ok := tt.AccessByRole(ui.RoleButton, "Details")
	if !ok || !info.Expanded || !open {
		t.Fatal("expanded state did not update immediately")
	}
	tt.Advance(80 * time.Millisecond)
	openingY := afterY()
	tt.Advance(250 * time.Millisecond)
	openedY := afterY()
	if !(closedY < openingY && openingY < openedY) {
		t.Fatalf("opening is not gradual: closed=%v intermediate=%v open=%v", closedY, openingY, openedY)
	}
	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	info, _ = tt.AccessByRole(ui.RoleButton, "Details")
	if info.Expanded || open {
		t.Fatal("collapsed state did not update immediately")
	}
	tt.Advance(80 * time.Millisecond)
	closingY := afterY()
	if !(closedY < closingY && closingY < openedY) {
		t.Fatalf("closing is not gradual: closed=%v intermediate=%v open=%v", closedY, closingY, openedY)
	}
	// Reversing while closing must reopen smoothly from the current height.
	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(250 * time.Millisecond)
	if y := afterY(); !open || y != openedY {
		t.Fatalf("reversing close left open=%v, y=%v, want %v", open, y, openedY)
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	if y := afterY(); open || y != closedY {
		t.Fatalf("reduced motion did not close immediately: open=%v, y=%v, want %v", open, y, closedY)
	}
}

func TestLineComposesWithInteractiveElements(t *testing.T) {
	var linkClicks, buttonClicks int
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		Trace(c, func() {
			link := ui.ButtonBase(c).Role(ui.RoleLink).Label("Open reference")
			link.Children(func() { Line(c, dot, "Open reference", "", Done) })
			if link.Clicked() {
				linkClicks++
			}
			button := ui.ButtonBase(c).Role(ui.RoleButton).Label("Open dialog")
			button.Children(func() { Line(c, dot, "Open dialog", "3 results", Done) })
			if button.Clicked() {
				buttonClicks++
			}
		})
	}, 400, 180)
	if _, ok := tt.AccessByRole(ui.RoleLink, "Open reference"); !ok {
		t.Fatal("link is absent from the accessibility tree")
	}
	if err := tt.Click("Open reference"); err != nil {
		t.Fatal(err)
	}
	if linkClicks != 1 || buttonClicks != 0 {
		t.Fatalf("link clicks=%d, button clicks=%d", linkClicks, buttonClicks)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if buttonClicks != 1 {
		t.Fatalf("keyboard button clicks=%d, want 1", buttonClicks)
	}
}

func TestLongTitleLeavesRoomForDescription(t *testing.T) {
	const title = "A very long trace title that should not push the duration outside the available width"
	for _, collapsible := range []bool{false, true} {
		t.Run(fmt.Sprint(collapsible), func(t *testing.T) {
			open := false
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				ui.Column(c).Width(200).Children(func() {
					Trace(c, func() {
						if collapsible {
							Collapsible(c, &open, dot, title, "12ms", Done, func() {})
						} else {
							Line(c, dot, title, "12ms", Done)
						}
					})
				})
			}, 400, 150)
			desc, ok := tt.Find("12ms")
			if !ok || desc.X+desc.W > 201 {
				t.Fatalf("description escaped the 200px trace: %+v, found %v", desc, ok)
			}
			if collapsible {
				trigger, ok := tt.AccessByRole(ui.RoleButton, title)
				if !ok || trigger.Bounds.X+trigger.Bounds.W > 201 {
					t.Fatalf("trigger escaped the 200px trace: %+v, found %v", trigger.Bounds, ok)
				}
			}
		})
	}
}

func TestStatusAppearanceAndRunningIcon(t *testing.T) {
	render := func(status Status, icon *ui.SVG, collapsible bool) []byte {
		open := false
		tt := ui.NewTesterWith(func(c *ui.Context) {
			theme.Apply(c)
			Trace(c, func() {
				if collapsible {
					Collapsible(c, &open, icon, "Task", "", status, func() {})
				} else {
					Line(c, icon, "Task", "", status)
				}
			})
		}, 200, 80, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true, TextScale: 1}})
		return append([]byte(nil), tt.Image().Pix...)
	}
	for _, collapsible := range []bool{false, true} {
		t.Run(fmt.Sprint(collapsible), func(t *testing.T) {
			done := render(Done, dot, collapsible)
			if bytes.Equal(done, render(Error, dot, collapsible)) {
				t.Error("error should use a different color")
			}
			if bytes.Equal(done, render(Pending, dot, collapsible)) {
				t.Error("pending should be faded")
			}
			if bytes.Equal(render(Running, dot, collapsible), render(Running, nil, collapsible)) {
				t.Error("running should retain the supplied icon instead of replacing it with the fallback spinner")
			}
		})
	}
}

func TestRunningTitleFitsAndRespectsReducedMotion(t *testing.T) {
	const title = "A long running trace title that needs to leave space for the duration"
	for _, reduce := range []bool{false, true} {
		t.Run(fmt.Sprint(reduce), func(t *testing.T) {
			tt := ui.NewTesterWith(func(c *ui.Context) {
				theme.Apply(c)
				ui.Column(c).Width(200).Children(func() {
					Trace(c, func() { Line(c, dot, title, "12ms", Running) })
				})
			}, 400, 150, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduce, TextScale: 1}})
			desc, ok := tt.Find("12ms")
			if !ok || desc.X+desc.W > 201 {
				t.Fatalf("description escaped the 200px trace: %+v, found %v", desc, ok)
			}
		})
	}
}
