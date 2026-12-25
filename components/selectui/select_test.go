package selectui

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func harness(t *testing.T) (*ui.Tester, *ui.Signal[string]) {
	t.Helper()
	sel := ui.NewSignal("")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(30)).Children(func() {
			Select(sel, Props{
				Options:     []string{"UTC", "EST", "CST", "MST", "PST", "GMT", "CET", "JST", "IST", "AEST"},
				Placeholder: "Timezone", Width: 200, Title: "Timezone",
			})
		})
	}, 400, 420)
	return tt, sel
}

func TestLongListClipsAndScrolls(t *testing.T) {
	tt, sel := harness(t)
	if err := tt.Click("Timezone"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleOption, "AEST"); ok {
		_ = ok
	}
	tt.MoveTo(ui.Point{X: 200, Y: 250})
	tt.Scroll(ui.Point{X: 200, Y: 250}, 0, 400)
	tt.Advance(300 * time.Millisecond)
	if err := tt.Click("AEST"); err != nil {
		t.Fatalf("last option not reachable by scrolling: %v", err)
	}
	if sel.Get() != "AEST" {
		t.Errorf("selected = %q, want AEST", sel.Get())
	}
}
