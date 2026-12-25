package checkbox

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestLabelTextToggles(t *testing.T) {
	checked := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			WithLabel(checked, "Accept terms and conditions", Props{Title: "Accept terms"})
		})
	}, 320, 200)
	info, ok := tt.AccessByRole(ui.RoleCheckBox, "Accept terms")
	if !ok {
		t.Fatal("no checkbox")
	}
	b := info.Bounds
	tt.Press(ui.Point{X: b.X + b.W + 60, Y: b.Y + b.H/2}, 0)
	tt.Release(ui.Point{X: b.X + b.W + 60, Y: b.Y + b.H/2})
	tt.Advance(100 * time.Millisecond)
	if !checked.Get() {
		t.Error("clicking the label text did not toggle")
	}
}

func TestBoxClickTogglesOnce(t *testing.T) {
	checked := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			WithLabel(checked, "Accept terms", Props{Title: "Accept terms"})
		})
	}, 320, 200)
	info, _ := tt.AccessByRole(ui.RoleCheckBox, "Accept terms")
	b := info.Bounds
	tt.Press(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}, 0)
	tt.Release(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Advance(100 * time.Millisecond)
	if !checked.Get() {
		t.Error("clicking the box did not leave it checked (double toggle?)")
	}
}
