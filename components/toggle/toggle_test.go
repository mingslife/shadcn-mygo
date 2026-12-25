package toggle

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestClickStaysPressed(t *testing.T) {
	on := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			Toggle(on, "Bold", Props{Title: "Bold"})
		})
	}, 320, 200)
	if err := tt.Click("Bold"); err != nil {
		t.Fatal(err)
	}
	if !on.Get() {
		t.Error("toggle did not stay pressed")
	}
}
