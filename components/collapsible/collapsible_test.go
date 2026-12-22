package collapsible

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// The composed parts toggle from a styled trigger and reveal the panel.
func TestPartsToggle(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(16).Children(func() {
			var p Parts
			ui.Row(c).FillWidth().Children(func() {
				ui.Text(c, "Order #4189").Grow(1).FontSize(14)
				p = New(c, &open)
				p.Trigger().Label("Toggle details").Size(32, 32).Center().
					Cursor(ui.CursorPointer)
			})
			p.Content(func() {
				ui.Text(c, "Shipping address").FontSize(14)
			})
		})
	}, 360, 240)
	if tt.HasText("Shipping address") {
		t.Fatal("panel shows while closed")
	}
	if err := tt.Click("Toggle details"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	if !open {
		t.Fatal("trigger did not open")
	}
	if !tt.HasText("Shipping address") {
		t.Fatal("panel did not show")
	}
	if err := tt.Click("Toggle details"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	if open || tt.HasText("Shipping address") {
		t.Fatal("trigger did not close")
	}
}
