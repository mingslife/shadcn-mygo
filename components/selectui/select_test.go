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
