package collapsible

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestPartsToggle(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			var p Parts
			ui.Row().Style(s.Width(s.Fill)).Children(func() {
				ui.Text("Order #4189").Style(s.Grow(1), s.FontSize(14))
				p = New(open)
				p.Trigger().Label("Toggle details").Style(s.Width(32), s.Height(32), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer))
			})
			p.Content(func() {
				ui.Text("Shipping address").Style(s.FontSize(14))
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
	if !open.Get() {
		t.Fatal("trigger did not open")
	}
	if !tt.HasText("Shipping address") {
		t.Fatal("panel did not show")
	}
	if err := tt.Click("Toggle details"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	if open.Get() || tt.HasText("Shipping address") {
		t.Fatal("trigger did not close")
	}
}
