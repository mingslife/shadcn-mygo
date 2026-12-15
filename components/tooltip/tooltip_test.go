package tooltip

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	btn "github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Hover in and out across several frames: the Exit copy repaints the tip
// after its element expired; the Draw closure must not touch it then.
func TestExitDoesNotPanic(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			b := btn.Button(c, "Hover", btn.ButtonProps{Variant: btn.Outline, Title: "Tip"})
			Tooltip(c, b, "Add to library")
		})
	}, 320, 200)
	info, ok := tt.AccessByRole(ui.RoleButton, "Tip")
	if !ok {
		t.Fatal("no button")
	}
	b := info.Bounds
	tt.Move(b.X+b.W/2, b.Y+b.H/2)
	tt.Advance(300 * time.Millisecond)
	tt.Move(5, 5)
	tt.Advance(500 * time.Millisecond) // Exit copy painting
	tt.Move(b.X+b.W/2, b.Y+b.H/2)
	tt.Advance(300 * time.Millisecond)
}
