package switchui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	lb "github.com/mingslife/shadcn-mygo/components/label"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestLabelClickToggles(t *testing.T) {
	on := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			ui.Row(c).Gap(8).Center().Children(func() {
				track := Switch(c, &on, Props{Title: "Airplane Mode"})
				lb.For(lb.Label(c, "Airplane Mode", lb.Props{}), track)
			})
		})
	}, 320, 200)
	info, ok := tt.AccessByRole(ui.RoleSwitch, "Airplane Mode")
	if !ok {
		t.Fatal("no switch named Airplane Mode")
	}
	b := info.Bounds
	// Click on the label text, right of the 32px track.
	tt.Press(b.X+b.W+40, b.Y+b.H/2)
	tt.Release(b.X+b.W+40, b.Y+b.H/2)
	tt.Advance(100 * time.Millisecond)
	if !on {
		t.Error("clicking the label did not toggle the switch")
	}
}
