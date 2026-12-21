package tooltip

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	btn "github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Hover in and out across several frames: the Exit copy repaints the tip
// after its element expired; the Draw closure must not touch it then.
func TestExitDoesNotPanic(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			b := btn.Button("Hover", btn.ButtonProps{Variant: btn.Outline, Title: "Tip"})
			Tooltip(b, "Add to library")
		})
	}, 320, 200)
	info, ok := tt.AccessByRole(ui.RoleButton, "Tip")
	if !ok {
		t.Fatal("no button")
	}
	b := info.Bounds
	tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Advance(300 * time.Millisecond)
	tt.MoveTo(ui.Point{X: 5, Y: 5})
	tt.Advance(500 * time.Millisecond) // Exit copy painting
	tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Advance(300 * time.Millisecond)
}
