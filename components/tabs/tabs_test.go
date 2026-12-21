package tabs

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestClickChoosesTab(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			Tabs(selected, []string{"Account", "Password"})
		})
	}, 320, 200)
	if err := tt.Click("Password"); err != nil {
		t.Fatal(err)
	}
	if selected.Get() != 1 {
		t.Errorf("selected = %d, want 1", selected.Get())
	}
}
