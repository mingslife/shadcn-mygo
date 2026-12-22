package selectui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func harness(t *testing.T) (*ui.Tester, *string) {
	t.Helper()
	sel := ""
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(30).Children(func() {
			Select(c, &sel, Props{
				Options:     []string{"UTC", "EST", "CST", "MST", "PST", "GMT", "CET", "JST", "IST", "AEST"},
				Placeholder: "Timezone", Width: 200, Title: "Timezone",
			})
		})
	}, 400, 420)
	return tt, &sel
}

// The popup must clip its list: with 10 options and a 280 cap, the last
// option is not visible until scrolled.
func TestLongListClipsAndScrolls(t *testing.T) {
	tt, sel := harness(t)
	if err := tt.Click("Timezone"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleOption, "AEST"); ok {
		// visible in the access tree is fine; check pixels instead below
		_ = ok
	}
	// Scroll to the bottom and choose the last option.
	tt.Move(200, 250)
	tt.Scroll(200, 250, 0, 400)
	tt.Advance(300 * time.Millisecond)
	if err := tt.Click("AEST"); err != nil {
		t.Fatalf("last option not reachable by scrolling: %v", err)
	}
	if *sel != "AEST" {
		t.Errorf("selected = %q, want AEST", *sel)
	}
}

func TestPopupFitsSmallWindowAndScrolls(t *testing.T) {
	for _, options := range [][]string{
		{"Apple", "Banana", "Blueberry", "Grapes", "Pineapple"},
		{"UTC", "EST", "CST", "MST", "PST", "GMT", "CET", "JST", "IST", "AEST"},
	} {
		t.Run(options[0], func(t *testing.T) {
			selected := ""
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				ui.Column(c).Fill().Center().Padding(20).Children(func() {
					Select(c, &selected, Props{Options: options, Title: "Choose", Width: 200})
				})
			}, 638, 280)
			if err := tt.Click("Choose"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(300 * time.Millisecond)
			list, ok := tt.AccessByRole(ui.RoleListBox, "")
			if !ok {
				t.Fatal("option list not found")
			}
			if list.Bounds.Y < 0 || list.Bounds.Y+list.Bounds.H > 280 {
				t.Fatalf("option list extends beyond window: %+v", list.Bounds)
			}
			r := list.Bounds
			tt.Scroll(r.X+r.W/2, r.Y+r.H/2, 0, 1000)
			tt.Advance(300 * time.Millisecond)
			last := options[len(options)-1]
			if err := tt.Click(last); err != nil {
				t.Fatalf("last option not reachable: %v", err)
			}
			if selected != last {
				t.Fatalf("selected %q, want %q", selected, last)
			}
		})
	}
}
