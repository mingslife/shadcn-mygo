package togglegroup

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestItemsToggleIndependently(t *testing.T) {
	bold, italic := ui.NewSignal(false), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			Group(Props{}, func() {
				Item(bold, "Bold", nil)
				Item(italic, "Italic", nil)
			})
		})
	}, 320, 200)
	if err := tt.Click("Bold"); err != nil {
		t.Fatal(err)
	}
	if !bold.Get() || italic.Get() {
		t.Errorf("bold=%v italic=%v, want bold only", bold.Get(), italic.Get())
	}
	if err := tt.Click("Italic"); err != nil {
		t.Fatal(err)
	}
	if !bold.Get() || !italic.Get() {
		t.Errorf("bold=%v italic=%v, want both", bold.Get(), italic.Get())
	}
}
