package popover

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	btn "github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestTriggerTogglesPanel(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			b := btn.Button("Open", btn.ButtonProps{Variant: btn.Outline, Title: "Open"})
			Popover(b, open, Props{}, func() {
				ui.Text("Dimensions")
			})
		})
	}, 400, 300)
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	if !open.Get() {
		t.Fatal("clicking the trigger did not open")
	}
	if _, ok := tt.AccessByRole(ui.RolePopup, ""); !ok {
		t.Errorf("no popup exposed; texts %q", tt.Texts())
	}
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	if open.Get() {
		t.Error("clicking the trigger again did not close")
	}
}
