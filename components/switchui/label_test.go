package switchui

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	lb "github.com/mingslife/shadcn-mygo/components/label"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestLabelClickToggles(t *testing.T) {
	on := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				track := Switch(on, Props{Title: "Airplane Mode"})
				lb.For(lb.Label("Airplane Mode", lb.Props{}), track)
			})
		})
	}, 320, 200)
	info, ok := tt.AccessByRole(ui.RoleSwitch, "Airplane Mode")
	if !ok {
		t.Fatal("no switch named Airplane Mode")
	}
	b := info.Bounds
	// Click on the label text, right of the 32px track.
	tt.Press(ui.Point{X: b.X + b.W + 40, Y: b.Y + b.H/2}, 0)
	tt.Release(ui.Point{X: b.X + b.W + 40, Y: b.Y + b.H/2})
	tt.Advance(100 * time.Millisecond)
	if !on.Get() {
		t.Error("clicking the label did not toggle the switch")
	}
}
